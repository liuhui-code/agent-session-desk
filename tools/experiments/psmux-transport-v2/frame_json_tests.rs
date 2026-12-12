use super::*;
#[test]
fn metadata_serialization_cannot_allocate_outside_the_full_transport_pool() {
    let baseline = crate::transport_memory::tests::quiescent_baseline();
    let pool = crate::transport_memory::global();
    let held = pool.take(crate::transport_memory::LIMIT - baseline).unwrap();
    assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire), crate::transport_memory::LIMIT);
    let value = serde_json::json!({"style":"owned synthetic metadata"});
    assert!(
        encode(&value).is_err(),
        "metadata serialization bypassed the full common pool"
    );
    drop(held);
    assert!(encode(&value).is_ok());
}

#[test]
fn invalid_or_incomplete_utf8_never_completes_as_a_valid_prefix() {
    let mut output = CaptureText::new();
    let mut writer = Utf8Writer::new(&mut output);
    assert!(writer.write_all(&[b'a', 0xff]).is_err());
    assert!(
        writer.complete().is_err(),
        "invalid UTF-8 completed as its valid prefix"
    );
}

#[test]
fn serde_bytes_match_legacy_encoding_and_every_unicode_split_is_supported() {
    let value =
        serde_json::json!({"owned":"界e\u{301}🙂\n\u{000c}","flags":[true,false],"width":5});
    let encoded = encode(&value).unwrap();
    assert_eq!(&*encoded, serde_json::to_string(&value).unwrap());
    let raw = "界e\u{301}🙂".as_bytes();
    for split in 0..=raw.len() {
        let mut out = CaptureText::new();
        let mut writer = Utf8Writer::new(&mut out);
        writer.write_all(&raw[..split]).unwrap();
        writer.write_all(&raw[split..]).unwrap();
        writer.complete().unwrap();
        assert_eq!(out.finish().unwrap().as_bytes(), raw);
    }
    let mut out = CaptureText::new();
    let mut writer = Utf8Writer::new(&mut out);
    writer.write_all(&[0xe7]).unwrap();
    assert!(writer.complete().is_err());
}

#[test]
fn serializer_errors_do_not_export_metadata_values() {
    struct Bad;
    impl serde::Serialize for Bad {
        fn serialize<S: serde::Serializer>(&self, _: S) -> Result<S::Ok, S::Error> {
            Err(serde::ser::Error::custom(
                "private synthetic metadata value",
            ))
        }
    }
    let error = match encode(&Bad) {
        Ok(_) => panic!("invalid serializer accepted"),
        Err(e) => e,
    };
    assert!(!format!("{error:?}").contains("private"));
}
