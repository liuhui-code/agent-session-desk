// ASD original MIT. Isolated real sockets; public fixture bytes only.
use super::*;
use std::net::TcpListener;
use std::thread;
fn probe(timeout: Duration, respond: impl FnOnce(&mut TcpStream) + Send + 'static) -> io::Result<String> {
    let listener=TcpListener::bind("127.0.0.1:0").unwrap();
    let address=listener.local_addr().unwrap();
    let server=thread::spawn(move || {
        let (mut stream,_)=listener.accept().unwrap();
        stream.set_read_timeout(Some(Duration::from_secs(2))).unwrap();
        let mut request=Vec::new();Read::by_ref(&mut stream).take(256*1024+512).read_to_end(&mut request).unwrap();
        assert_eq!(request,b"AUTH public\nlist-sessions -F public\n");
        respond(&mut stream);
    });
    let stream=TcpStream::connect(address).unwrap();
    let value=query(stream,"public","list-sessions -F public\n",Instant::now()+timeout);
    server.join().unwrap(); value
}
#[test]
fn listing_preserves_complete_unicode_multiline_and_literal_error_data() {
    let value=probe(Duration::from_secs(2),|stream| {
        stream.write_all(b"OK\n").unwrap();
        for chunk in "ERROR: literal\n界🐈\n".as_bytes().chunks(2) {
            stream.write_all(chunk).unwrap();
        }
    }).unwrap();
    assert_eq!(value,"ERROR: literal\n界🐈\n");
    assert_eq!(probe(Duration::from_secs(2),|stream| {stream.write_all(b"OK\n\n").unwrap();}).unwrap(),"\n");
}
#[test]
fn listing_rejects_auth_only_partial_eof_and_invalid_utf8() {
    for bytes in [&b"OK\n"[..],&b"OK\npartial"[..]] {
        let bytes=bytes.to_vec();
        assert_eq!(probe(Duration::from_secs(2),move |stream| {stream.write_all(&bytes).unwrap();}).unwrap_err().kind(),io::ErrorKind::UnexpectedEof);
    }
    assert_eq!(probe(Duration::from_secs(2),|stream| {stream.write_all(b"OK\n\xff\n").unwrap();}).unwrap_err().kind(),io::ErrorKind::InvalidData);
}
#[test]
fn listing_stall_and_progress_cannot_extend_original_total() {
    let value=probe(Duration::from_millis(80),|stream| {
        stream.write_all(b"OK\npartial").unwrap();thread::sleep(Duration::from_millis(160));
    });
    assert_eq!(value.unwrap_err().kind(),io::ErrorKind::TimedOut);
    let value=probe(Duration::from_millis(150),|stream| {
        stream.write_all(b"OK\n").unwrap();
        for _ in 0..20 { if stream.write_all(b"x").is_err(){break};thread::sleep(Duration::from_millis(20)); }
    });
    assert_eq!(value.unwrap_err().kind(),io::ErrorKind::TimedOut);
}
#[test]
fn listing_size_boundary_never_returns_a_prefix() {
    let text=probe(Duration::from_secs(3),|stream| {
        stream.write_all(b"OK\n").unwrap();
        stream.write_all(&vec![b'x';BODY-1]).unwrap();stream.write_all(b"\n").unwrap();
    }).unwrap();assert_eq!(text.len(),BODY);
    let value=probe(Duration::from_secs(3),|stream| {
        stream.write_all(b"OK\n").unwrap();let _=stream.write_all(&vec![b'x';BODY+1]);
    });
    assert_eq!(value.unwrap_err().kind(),io::ErrorKind::InvalidData);
}
#[test]
fn listing_auth_failure_and_io_diagnostics_do_not_expose_response_text() {
    let error=probe(Duration::from_secs(2),|stream| {stream.write_all(b"ERROR: secret-key\n").unwrap();}).unwrap_err();
    assert_eq!(error.kind(),io::ErrorKind::PermissionDenied);assert!(!error.to_string().contains("secret-key"));
    let error=safe(io::Error::new(io::ErrorKind::ConnectionReset,"private-body"),"terminal listing reply read failed");
    assert_eq!(error.kind(),io::ErrorKind::ConnectionReset);assert!(!error.to_string().contains("private-body"));
}
#[test]
fn listing_deadline_and_invalid_key_are_checked_without_replay() {
    assert!(remaining(Instant::now()-Duration::from_secs(1)).is_err());
    let root=std::env::temp_dir().join(format!("asd-listing-key-{}",std::process::id()));
    std::fs::create_dir_all(&root).unwrap();let path=root.join("public");
    std::fs::write(&path,vec![b'x';257]).unwrap();
    assert!(key(&path,Instant::now()+Duration::from_secs(2)).is_err());
    std::fs::write(&path,b"public\n").unwrap();
    assert_eq!(key(&path,Instant::now()+Duration::from_secs(2)).unwrap(),"public");
    std::fs::remove_file(path).unwrap();std::fs::remove_dir(root).unwrap();
}
