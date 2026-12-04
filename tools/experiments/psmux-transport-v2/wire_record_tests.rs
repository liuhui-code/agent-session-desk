use super::*;

#[test]
fn oversized_complete_message_writes_no_header_or_prefix() {
    let mut sink = Vec::new();
    let error = write_message(&mut sink, Kind::View, 1, &vec![b'x'; MAX_VIEW + 1]).unwrap_err();
    assert_eq!(error.reason, "message-limit");
    assert!(sink.is_empty());
}

#[test]
fn complete_message_writes_borrow_original_payload_across_fragments() {
    let data = vec![b'x'; 100000];
    let start = data.as_ptr() as usize;
    let end = start + data.len();
    struct Sink {
        start: usize,
        end: usize,
        bodies: usize,
        headers: usize,
    }
    impl std::io::Write for Sink {
        fn write(&mut self, bytes: &[u8]) -> std::io::Result<usize> {
            let p = bytes.as_ptr() as usize;
            if bytes.len() == HEADER_BYTES {
                self.headers += 1
            } else {
                assert!(
                    p >= self.start && p + bytes.len() <= self.end,
                    "record body copied outside original payload"
                );
                self.bodies += bytes.len()
            };
            Ok(bytes.len())
        }
        fn flush(&mut self) -> std::io::Result<()> {
            Ok(())
        }
    }
    let mut sink = Sink {
        start,
        end,
        bodies: 0,
        headers: 0,
    };
    write_message(&mut sink, Kind::View, 1, &data).unwrap();
    assert_eq!(sink.bodies, data.len());
    assert_eq!(sink.headers, 2);
}
use std::io::{self, Cursor, Read, Write};

#[test]
fn independent_header_golden_round_trips() {
    let bytes = [
        0, 0, 0, 26, 2, 4, 0, 3, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 2, b'{', b'}',
    ];
    let record = read_record(&mut Cursor::new(bytes)).unwrap().unwrap();
    assert_eq!(record.kind, Kind::View);
    assert_eq!(record.id, 7);
    assert_eq!(record.data, b"{}");
    let mut output = Vec::new();
    write_record(&mut output, &record).unwrap();
    assert_eq!(output, bytes);
}

struct NoPayload;
impl Read for NoPayload {
    fn read(&mut self, _: &mut [u8]) -> io::Result<usize> {
        panic!("invalid header read payload")
    }
}

#[test]
fn invalid_headers_are_rejected_before_payload_allocation_or_read() {
    let mut original = Vec::new();
    write_record(
        &mut original,
        &Record {
            kind: Kind::View,
            id: 1,
            flags: FIRST | LAST,
            offset: 0,
            total: 2,
            data: b"{}".to_vec(),
        },
    )
    .unwrap();
    for mutation in 0..9 {
        let mut header = original[..HEADER_BYTES].to_vec();
        match mutation {
            0 => header[4] = 3,
            1 => header[5] = 99,
            2 => header[7] = 7,
            3 => header[8..16].fill(0),
            4 => header[20..24].copy_from_slice(&((MAX_VIEW + 1) as u32).to_be_bytes()),
            5 => header[16..20].fill(255),
            6 => header[7] = FIRST as u8,
            7 => {
                header[5] = Kind::Control as u8;
                header[20..24].copy_from_slice(&((MAX_CONTROL + 1) as u32).to_be_bytes());
            }
            _ => {
                header[5] = Kind::Input as u8;
                header[20..24].copy_from_slice(&((MAX_ACTION + 1) as u32).to_be_bytes());
            }
        }
        assert!(
            read_record(&mut Cursor::new(header).chain(NoPayload)).is_err(),
            "mutation {mutation}"
        );
    }
}

struct PartialWriter {
    left: usize,
}
impl Write for PartialWriter {
    fn write(&mut self, data: &[u8]) -> io::Result<usize> {
        if self.left == 0 {
            return Err(io::Error::new(
                io::ErrorKind::TimedOut,
                "synthetic://private?secret",
            ));
        }
        let n = data.len().min(self.left);
        self.left -= n;
        Ok(n)
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}

#[test]
fn partial_writes_report_stage_and_never_format_raw_io_error() {
    let record = Record {
        kind: Kind::View,
        id: 1,
        flags: FIRST | LAST,
        offset: 0,
        total: 2,
        data: b"{}".to_vec(),
    };
    for (left, phase, progress) in [(10, "header-write", 10), (25, "body-write", 1)] {
        let error = write_record(&mut PartialWriter { left }, &record).unwrap_err();
        assert_eq!(error.phase, phase);
        assert_eq!(error.read, progress);
        assert_eq!(error.io_kind, Some(io::ErrorKind::TimedOut));
        assert!(!error.to_string().contains("private"));
        assert!(!format!("{error:?}").contains("secret"));
    }
}
#[test]
fn header_inspection_and_exact_body_destination_precede_payload_read() {
    let record = crate::wire_record::Record {
        kind: crate::wire_record::Kind::Control,
        flags: crate::wire_record::FIRST | crate::wire_record::LAST,
        id: 7,offset: 0,total: 2,data: b"{}".to_vec(),
    };
    let mut encoded=Vec::new();
    crate::wire_record::write_record(&mut encoded,&record).unwrap();
    let mut r=std::io::Cursor::new(encoded);
    let header=crate::wire_record::read_header(&mut r).unwrap().unwrap();
    assert_eq!(r.position(),24);
    assert_eq!(header.bytes,2);
    assert!(crate::wire_record::read_body(&mut r,header,&mut[0;1]).is_err());
    assert_eq!(r.position(),24);
    let mut body=[0;2];
    crate::wire_record::read_body(&mut r,header,&mut body).unwrap();
    assert_eq!(&body,b"{}");
    assert!(crate::wire_record::read_header(&mut r).unwrap().is_none());
}
