// ASD original MIT. Public synthetic loopback; not AUTH/native/Windows evidence.
use std::io::{BufReader, Read};
use std::net::{TcpListener, TcpStream};
use std::sync::{
    atomic::{AtomicUsize, Ordering},
    mpsc, Arc,
};
use std::time::{Duration, Instant};
use transport_endpoint_rpc::{test_cell, Client, Info};
use transport_endpoint_state::{error, Pending, Phase, Shared};

fn state() -> Arc<Shared> {
    let s = Shared::new(Info::new(), 1).unwrap();
    {
        let mut v = s.state.lock().unwrap();
        v.view_until = None;
        v.phase = Phase::Idle;
    }
    s
}
fn expired_state(s: &Arc<Shared>, reason: &str) {
    let c = Arc::new(Client(AtomicUsize::new(0)));
    let (tx, _) = mpsc::channel();
    transport_endpoint_watch::run(s, &c, &tx);
    assert_eq!(c.0.load(Ordering::Acquire), 1);
    let v = s.state.lock().unwrap();
    assert!(v.closed);
    assert_eq!(v.failure.as_ref().unwrap().reason, reason);
}
fn state_contracts() {
    let past = Instant::now() - Duration::from_millis(1);
    let s = state();
    {
        let mut v = s.state.lock().unwrap();
        v.phase = Phase::AwaitAck(past);
        v.view_until = Some(past + Duration::from_secs(1));
        v.pong(2, 2).unwrap();
    }
    expired_state(&s, "consumer-stalled");
    let s = state();
    s.state.lock().unwrap().view_until = Some(past);
    expired_state(&s, "view-send-timeout");
    for (result, delivered) in [
        (None, false),
        (Some(Ok(Info::new())), false),
        (Some(Ok(Info::new())), true),
        (Some(Err(error("native-first"))), true),
    ] {
        let s = state();
        let completed = delivered && result.as_ref().is_some_and(|r| r.is_ok());
        let native_error = delivered && result.as_ref().is_some_and(|r| r.is_err());
        {
            let mut v = s.state.lock().unwrap();
            v.phase = Phase::Capturing;
            v.pending = Some(Pending {
                update: false,
                resync: false,
                dispatch: None,
                receiver: reply_payload::receiver(delivered),
                info: test_cell(result),
                request: 2,
                until: past,
                ready: None,
            });
        }
        if completed {
            s.state
                .lock()
                .unwrap()
                .pending
                .as_mut()
                .unwrap()
                .poll()
                .unwrap();
            assert!(transport_endpoint_watch::deadline(&s.state.lock().unwrap()).is_none());
            // A completed native capture may wait for the writer; it must not
            // inherit the now-obsolete capture timer.
            stop_idle_watcher(&s);
        } else {
            expired_state(
                &s,
                if native_error {
                    "native-first"
                } else {
                    "producer-timeout"
                },
            );
        }
    }
}
fn stop_idle_watcher(s: &Arc<Shared>) {
    let c = Arc::new(Client(AtomicUsize::new(0)));
    let (tx, _) = mpsc::channel();
    std::thread::scope(|scope| {
        let h = scope.spawn(|| transport_endpoint_watch::run(s, &c, &tx));
        std::thread::sleep(Duration::from_millis(15));
        assert!(
            !s.state.lock().unwrap().closed,
            "completed capture was timed out"
        );
        assert_eq!(c.0.load(Ordering::Acquire), 0);
        s.finish(None);
        h.join().unwrap();
    });
    assert!(
        s.state.lock().unwrap().failure.is_none(),
        "normal close became a failure"
    );
}
fn ack_retires_timer() {
    let s = state();
    s.state.lock().unwrap().phase = Phase::AwaitAck(Instant::now() + Duration::from_millis(80));
    let c = Arc::new(Client(AtomicUsize::new(0)));
    let (tx, _) = mpsc::channel();
    std::thread::scope(|scope| {
        let h = scope.spawn(|| transport_endpoint_watch::run(&s, &c, &tx));
        std::thread::sleep(Duration::from_millis(20));
        s.state.lock().unwrap().phase = Phase::Idle;
        s.wake.pulse();
        std::thread::sleep(Duration::from_millis(100));
        assert!(
            !s.state.lock().unwrap().closed,
            "old ACK timer terminated idle"
        );
        assert_eq!(c.0.load(Ordering::Acquire), 0);
        s.finish(None);
        h.join().unwrap();
    });
    assert!(
        s.state.lock().unwrap().failure.is_none(),
        "normal close became a failure"
    );
}
fn notify_all_contract() {
    let s = state();
    let ready = Arc::new(std::sync::Barrier::new(3));
    let (tx, rx) = mpsc::channel();
    std::thread::scope(|scope| {
        for _ in 0..2 {
            let (ready, tx, s) = (ready.clone(), tx.clone(), s.clone());
            scope.spawn(move || {
                let n = s.wake.generation();
                ready.wait();
                s.wake.wait(n, Duration::from_secs(1));
                tx.send(()).unwrap();
            });
        }
        ready.wait();
        std::thread::sleep(Duration::from_millis(30));
        s.wake.pulse();
        // Both real waiters must progress; an eventual one-second timeout is not
        // a successful notification. Scoped threads still reap on assertion.
        for _ in 0..2 {
            rx.recv_timeout(Duration::from_millis(300)).unwrap();
        }
    });
}
fn sockets() -> (TcpStream, TcpStream) {
    let listener = TcpListener::bind("127.0.0.1:0").unwrap();
    let peer = TcpStream::connect(listener.local_addr().unwrap()).unwrap();
    let (server, _) = listener.accept().unwrap();
    server.set_nodelay(true).unwrap();
    (server, peer)
}
fn expired_view_does_not_write_or_take_id() {
    let (server, mut peer) = sockets();
    let mut socket = transport_endpoint_io::Socket::new(BufReader::new(server)).unwrap();
    let mut output = socket.output().unwrap();
    let e = output
        .control_until(b"{}", Some(Instant::now() - Duration::from_millis(1)))
        .unwrap_err();
    assert_eq!(e.reason, "view-send-timeout");
    peer.set_read_timeout(Some(Duration::from_millis(40)))
        .unwrap();
    assert!(peer.read(&mut [0]).is_err(), "expired view wrote bytes");
    output.control(b"{}").unwrap();
    let h = wire_record::read_header(&mut peer).unwrap().unwrap();
    assert_eq!(h.id, 1, "expired view consumed output sequence");
}
fn blocked_output_does_not_block_revocation() {
    let (server, _unread_peer) = sockets();
    let mut socket = transport_endpoint_io::Socket::new(BufReader::new(server)).unwrap();
    let mut output = socket.output().unwrap();
    let s = state();
    let counter = Arc::new(AtomicUsize::new(0));
    let client = Arc::new(Client(AtomicUsize::new(0)));
    let (tx, _) = mpsc::channel();
    let (done, result) = mpsc::channel();
    let start = Instant::now();
    std::thread::scope(|scope| {
        let (s2, counter2) = (s.clone(), counter.clone());
        scope.spawn(move || {
            let data = [b'x'; 8192];
            let until = Instant::now() + Duration::from_secs(2);
            for _ in 0..8192 {
                // fixed 64MiB maximum attempted, one 8KiB buffer
                if s2.state.lock().unwrap().closed {
                    done.send(None).unwrap();
                    return;
                }
                match output.control_until(&data, Some(until)) {
                    Ok(()) => {
                        counter2.fetch_add(1, Ordering::Release);
                    }
                    Err(e) => {
                        done.send(Some(e)).unwrap();
                        return;
                    }
                }
            }
            panic!("fixture failed to establish backpressure");
        });
        let mut last = usize::MAX;
        loop {
            let n = counter.load(Ordering::Acquire);
            if n > 0 && n == last {
                break;
            }
            assert!(
                start.elapsed() < Duration::from_secs(1),
                "no stable blocked sink"
            );
            last = n;
            std::thread::sleep(Duration::from_millis(30));
        }
        assert!(result.try_recv().is_err(), "writer was not blocked");
        let due = Instant::now();
        s.state.lock().unwrap().phase = Phase::AwaitAck(due + Duration::from_millis(100));
        let w = scope.spawn(|| transport_endpoint_watch::run(&s, &client, &tx));
        while !s.state.lock().unwrap().closed {
            assert!(
                due.elapsed() < Duration::from_millis(500),
                "revocation waited for Write"
            );
            std::thread::sleep(Duration::from_millis(2));
        }
        assert!(
            result.try_recv().is_err(),
            "probe did not separate revoked from I/O returned"
        );
        w.join().unwrap();
        let e = result
            .recv_timeout(Duration::from_secs(3))
            .unwrap()
            .unwrap();
        assert!(
            start.elapsed() < Duration::from_secs(3),
            "interleaved control reset view budget"
        );
        assert!(
            e.io_kind.is_some(),
            "probe did not reach original socket write"
        );
        assert_eq!(
            s.state.lock().unwrap().failure.as_ref().unwrap().reason,
            "consumer-stalled"
        );
        println!(
            "blocked sink: complete_controls={} revocation_before_write_return=true total_ms={}",
            counter.load(Ordering::Acquire),
            start.elapsed().as_millis()
        );
    });
}
fn input_start_keeps_original_physical_record_deadline() {
    use std::io::Write;
    let listener = TcpListener::bind("127.0.0.1:0").unwrap();
    let address = listener.local_addr().unwrap();
    let producer = std::thread::spawn(move || {
        let mut stream = TcpStream::connect(address).unwrap();
        let mut bytes = Vec::new();
        wire_record::write_record(
            &mut bytes,
            &wire_record::Record {
                kind: wire_record::Kind::Input,
                flags: 3,
                id: 3,
                offset: 0,
                total: 2,
                data: b"{}".to_vec(),
            },
        )
        .unwrap();
        stream.write_all(&bytes[..1]).unwrap();
        std::thread::sleep(Duration::from_millis(4000));
        stream.write_all(&bytes[1..2]).unwrap();
        std::thread::sleep(Duration::from_millis(4500));
        stream.write_all(&bytes[2..25]).unwrap();
        std::thread::sleep(Duration::from_millis(1800));
        // Expiry may have closed the read side; never retry this record.
        let _ = stream.write_all(&bytes[25..]);
    });
    let (stream, _) = listener.accept().unwrap();
    let mut socket = transport_endpoint_io::Socket::new(BufReader::new(stream)).unwrap();
    let started = Instant::now();
    assert!(matches!(
        socket.message(None, true).unwrap(),
        Some(transport_ingress::Incoming::InputStart)
    ));
    let result = socket.message(None, true);
    let elapsed = started.elapsed();
    drop(socket);
    producer.join().unwrap();
    let e = result
        .err()
        .expect("input-start reset the original physical deadline");
    assert_eq!(
        (e.phase, e.reason, e.declared, e.read),
        ("body", "read-failed", 26, 25)
    );
    assert!(matches!(
        e.io_kind,
        Some(std::io::ErrorKind::TimedOut | std::io::ErrorKind::WouldBlock)
    ));
    println!("physical input-start boundary: elapsed_ms={} declared={} read={} original_10s_deadline=true",elapsed.as_millis(),e.declared,e.read);
}
fn main() {
    let pool = transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    input_start_keeps_original_physical_record_deadline();
    state_contracts();
    ack_retires_timer();
    notify_all_contract();
    expired_view_does_not_write_or_take_id();
    blocked_output_does_not_block_revocation();
    assert_eq!(
        pool.used.load(Ordering::Acquire),
        before,
        "probe retained an owner"
    );
    println!("deadline/state/actual Output contracts passed; pool returned to baseline");
}
