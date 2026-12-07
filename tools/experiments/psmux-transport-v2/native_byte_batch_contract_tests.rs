// Included with the actual writer fixture. Native sink is already blocked;
// every producer write must be admitted without depending on worker scheduling.
#[test]
fn legacy_small_byte_burst_below_payload_limit_does_not_exhaust_item_slots() {
    let mut f = Fixture::new();
    f.writer.as_mut().unwrap().write_all(b"B").unwrap();
    f.entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let block = vec![b'X'; 1024];
    for _ in 0..100 { f.writer.as_mut().unwrap().write_all(&block).unwrap(); }
    f.release();
    let target = 1 + 100 * 1024;
    let mut bytes = 0;
    while bytes < target { bytes = f.progress.recv_timeout(Duration::from_secs(2)).unwrap(); }
    assert_eq!(bytes, target);
    drop(f.writer.take());
    assert_eq!(f.ended.recv_timeout(Duration::from_secs(2)).unwrap(), target);
}
