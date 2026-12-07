// ASD original MIT. Original authenticated connection loop to original Main
// channel; controlled receiver only. No AppState, real PTY or Agent is claimed.
use crate::types::CtrlReq;
use std::io::{BufRead, Write};
use std::net::{Shutdown, TcpListener, TcpStream};
use std::sync::{mpsc, Arc, RwLock};
use std::time::Duration;

fn next_keys(rx: &mpsc::Receiver<CtrlReq>, expected: &str) {
    let until = std::time::Instant::now() + Duration::from_secs(1);
    loop {
        let message = rx
            .recv_timeout(until.saturating_duration_since(std::time::Instant::now()))
            .expect("original connection did not hand off a complete record");
        let (message, _input, _) = crate::input_request::unpack(message);
        if let CtrlReq::Input(crate::input_operation::Input::Keys(keys, literal)) = message {
            assert!(
                literal && keys.len() == 1 && keys[0] == expected,
                "decoded complete payload differs"
            );
            return;
        }
    }
}
#[test]
fn persistent_original_connection_preserves_partial_utf8_across_batch_timeout() {
    let baseline = crate::transport_memory::global()
        .used
        .load(std::sync::atomic::Ordering::Acquire);
    let listener = TcpListener::bind("127.0.0.1:0").unwrap();
    let address = listener.local_addr().unwrap();
    let (tx, rx) = mpsc::channel();
    let server = std::thread::spawn(move || {
        let (socket, _) = listener.accept().unwrap();
        crate::server::connection::handle_connection(
            socket,
            tx,
            "public-fixture-key",
            Arc::new(RwLock::new(std::collections::HashMap::new())),
        );
    });
    let mut client = TcpStream::connect(address).unwrap();
    client
        .set_read_timeout(Some(Duration::from_secs(2)))
        .unwrap();
    client.write_all(b"AUTH public-fixture-key\n").unwrap();
    let mut reader = std::io::BufReader::new(client.try_clone().unwrap());
    let mut ack = String::new();
    reader.read_line(&mut ack).unwrap();
    assert!(ack == "OK\n", "original AUTH did not complete");
    client
        .write_all(b"PERSISTENT\nsend-keys -l 'PUBLIC_BASE'\n")
        .unwrap();
    next_keys(&rx, "PUBLIC_BASE");
    let command = "send-keys -l 'PUBLIC界🙂'\n";
    let cut = command.find('界').unwrap() + 1;
    client.write_all(&command.as_bytes()[..cut]).unwrap();
    // The actual legacy batching socket timeout is 10ms, not CONTROL's 5s.
    std::thread::sleep(Duration::from_millis(40));
    client.write_all(&command.as_bytes()[cut..]).unwrap();
    next_keys(&rx, "PUBLIC界🙂");
    client.shutdown(Shutdown::Both).unwrap();
    drop(reader);
    drop(client);
    server.join().unwrap();
    // The original persistent writer exits asynchronously. Do not hand the
    // next shared-pool test a still-retiring fixture and create a false leak.
    let until = std::time::Instant::now() + Duration::from_secs(1);
    while crate::transport_memory::global()
        .used
        .load(std::sync::atomic::Ordering::Acquire)
        != baseline
    {
        assert!(
            std::time::Instant::now() < until,
            "original persistent fixture did not retire"
        );
        std::thread::sleep(Duration::from_millis(5));
    }
}
