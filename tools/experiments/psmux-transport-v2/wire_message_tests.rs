use super::*;
use crate::wire_record::{self, write_record, FIRST, LAST};
use std::io::Cursor;

#[test]
fn control_passes_incomplete_view_and_unicode_reassembles_atomically() {
    let body = "中文e\u{301}".repeat(20_000).into_bytes();
    let message = Message {
        kind: Kind::View,
        id: 1,
        data: body.clone(),
    };
    let mut parts = Fragments::new(&message).unwrap();
    let mut bytes = Vec::new();
    write_record(&mut bytes, &parts.next().unwrap()).unwrap();
    write_record(
        &mut bytes,
        &Record {
            kind: Kind::Control,
            id: 2,
            flags: FIRST | LAST,
            offset: 0,
            total: 4,
            data: b"ping".to_vec(),
        },
    )
    .unwrap();
    for part in parts {
        write_record(&mut bytes, &part).unwrap();
    }
    let mut reader = Cursor::new(bytes);
    let mut decoder = Decoder::default();
    let control = decoder.next(&mut reader).unwrap().unwrap();
    assert_eq!(control.kind, Kind::Control);
    assert_eq!(control.data, b"ping");
    let view = decoder.next(&mut reader).unwrap().unwrap();
    assert_eq!(view.id, 1);
    assert_eq!(view.data, body);
    assert!(decoder.next(&mut reader).unwrap().is_none());
}

#[test]
fn an_occupied_view_slot_cannot_be_bypassed_by_a_complete_new_view() {
    let mut bytes = Vec::new();
    write_record(
        &mut bytes,
        &Record {
            kind: Kind::View,
            id: 1,
            flags: FIRST,
            offset: 0,
            total: 4,
            data: b"ab".to_vec(),
        },
    )
    .unwrap();
    write_record(
        &mut bytes,
        &Record {
            kind: Kind::View,
            id: 2,
            flags: FIRST | LAST,
            offset: 0,
            total: 2,
            data: b"{}".to_vec(),
        },
    )
    .unwrap();
    let mut decoder = Decoder::default();
    let error = decoder.next(&mut Cursor::new(bytes)).unwrap_err();
    assert_eq!(error.reason, "assembly-slot-full");
    assert_eq!(
        decoder
            .next(&mut Cursor::new(Vec::new()))
            .unwrap_err()
            .reason,
        error.reason
    );
}

#[test]
fn exact_kind_limits_fragment_without_truncation_and_oversize_has_no_first_record() {
    for kind in [Kind::Control, Kind::Input, Kind::Event, Kind::View] {
        let mut message = Message {
            kind,
            id: 1,
            data: vec![0; kind.limit()],
        };
        let records: Vec<_> = Fragments::new(&message).unwrap().collect();
        assert_eq!(
            records.iter().map(|r| r.data.len()).sum::<usize>(),
            kind.limit()
        );
        assert!(records
            .iter()
            .all(|r| r.data.len() + wire_record::HEADER_BYTES <= wire_record::MAX_RECORD));
        assert_ne!(records.first().unwrap().flags & FIRST, 0);
        assert_ne!(records.last().unwrap().flags & LAST, 0);
        message.data.push(0);
        assert!(Fragments::new(&message).is_err());
    }
}
