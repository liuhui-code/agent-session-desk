use super::*;
use std::io::{Cursor, Read};
struct Source(Cursor<Vec<u8>>, usize);
impl Read for Source {
    fn read(&mut self, b: &mut [u8]) -> std::io::Result<usize> {
        self.0.read(b)
    }
}
impl Reader for Source {
    fn begin_record(&mut self) {
        self.1 += 1;
    }
}
fn record(kind: Kind, id: u64, offset: u32, total: u32, n: usize) -> wire::Record {
    wire::Record {
        kind,
        id,
        offset,
        total,
        flags: if offset == 0 { wire::FIRST } else { 0 }
            | if offset + n as u32 == total {
                wire::LAST
            } else {
                0
            },
        data: vec![b'a'; n],
    }
}
#[test]
fn one_paid_assembly_allows_control_but_not_a_second_input() {
    let mut bytes = Vec::new();
    for r in [
        record(Kind::Input, 3, 0, 70000, 65512),
        record(Kind::Control, 4, 0, 2, 2),
        record(Kind::Input, 3, 65512, 70000, 4488),
    ] {
        wire::write_record(&mut bytes, &r).unwrap();
    }
    let mut source = Source(Cursor::new(bytes), 0);
    let mut ingress = Ingress::new().unwrap();
    let baseline = global().used.load(std::sync::atomic::Ordering::Acquire);
    assert!(matches!(
        ingress.next(&mut source, true).unwrap(),
        Some(Incoming::InputStart)
    ));
    assert_eq!(
        global().used.load(std::sync::atomic::Ordering::Acquire),
        baseline
    );
    assert!(matches!(
        ingress.next(&mut source, true).unwrap(),
        Some(Incoming::Control(2))
    ));
    assert_eq!(ingress.payload(2), b"aa");
    assert!(matches!(
        ingress.next(&mut source, true).unwrap(),
        Some(Incoming::Input(70000))
    ));
    assert_eq!(ingress.input().len(), 70000);
    assert_eq!(source.1, 3);
    assert!(ingress.next(&mut source, true).unwrap().is_none());
    assert_eq!(
        global().used.load(std::sync::atomic::Ordering::Acquire),
        baseline
    );
}
#[test]
fn unselected_kind_and_bad_continuation_refuse_at_header() {
    let mut bytes = Vec::new();
    wire::write_record(&mut bytes, &record(Kind::Input, 3, 0, 2, 2)).unwrap();
    let mut source = Source(Cursor::new(bytes), 0);
    let mut ingress = Ingress::new().unwrap();
    assert_eq!(
        ingress.next(&mut source, false).err().unwrap().reason,
        "unexpected-kind"
    );
    assert_eq!(source.0.position(), wire::HEADER_BYTES as u64);
    let mut bytes = Vec::new();
    for r in [
        record(Kind::Input, 3, 0, 70000, 65512),
        record(Kind::Input, 3, 65000, 70000, 5000),
    ] {
        wire::write_record(&mut bytes, &r).unwrap();
    }
    let mut source = Source(Cursor::new(bytes), 0);
    let mut ingress = Ingress::new().unwrap();
    ingress.next(&mut source, true).unwrap();
    assert_eq!(
        ingress.next(&mut source, true).err().unwrap().reason,
        "fragment-order"
    );
    assert_eq!(source.0.position(), (wire::HEADER_BYTES * 2 + 65512) as u64);
}

#[test]
fn logical_assembly_inherits_original_first_byte_not_header_completion() {
    struct Timed(Source, Instant);
    impl Read for Timed {
        fn read(&mut self, b: &mut [u8]) -> std::io::Result<usize> {
            self.0.read(b)
        }
    }
    impl Reader for Timed {
        fn begin_record(&mut self) {
            self.0.begin_record();
        }
        fn record_started(&self) -> Option<Instant> {
            Some(self.1)
        }
    }
    let started = Instant::now() - Duration::from_secs(9);
    let mut bytes = Vec::new();
    wire::write_record(&mut bytes, &record(Kind::Input, 3, 0, 2, 2)).unwrap();
    let mut source = Timed(Source(Cursor::new(bytes), 0), started);
    let mut ingress = Ingress::new().unwrap();
    assert!(matches!(
        ingress.next(&mut source, true).unwrap(),
        Some(Incoming::InputStart)
    ));
    assert_eq!(ingress.end(), Some(started + Duration::from_secs(30)));
}

#[test]
fn accepted_connection_can_assemble_complete_input_without_new_global_quota() {
    let pool = global();
    let mut ingress = Ingress::new().unwrap();
    let paid = pool.used.load(std::sync::atomic::Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - paid).unwrap();
    let mut bytes = Vec::new();
    wire::write_record(&mut bytes, &record(Kind::Input, 3, 0, 300, 300)).unwrap();
    let mut source = Source(Cursor::new(bytes), 0);
    assert!(matches!(
        ingress.next(&mut source, true).unwrap(),
        Some(Incoming::InputStart)
    ));
    assert!(matches!(
        ingress.next(&mut source, true).unwrap(),
        Some(Incoming::Input(300))
    ));
    assert_eq!(ingress.input().len(), 300);
    drop(pressure);
    drop(ingress);
}
