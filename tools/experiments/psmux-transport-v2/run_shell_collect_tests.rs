// ASD original tests; adapted after reviewing a CodexSaver/DeepSeek draft.
// Pure collector oracle: the caller prepays workspace; no Main authority claim.
use super::*;
fn shell(script:&str)->Result<String,Failure> {
    let _memory=crate::transport_memory::global().take(6*1024*1024).unwrap();
    let mut command=std::process::Command::new("/bin/sh");command.args(["-c",script]);run(&mut command,||true)
}
#[test]
fn stdout_stderr_are_merged_in_original_order_and_newline_contract() {
    for (script,expected) in [
        ("printf err >&2; printf out","out\nerr"),
        ("printf 'out\\n'; printf err >&2","out\nerr"),
        ("printf err >&2","err"),
        ("printf fail; printf warn >&2; exit 7","fail\nwarn"),
        ("printf out","out"),
    ] {assert_eq!(shell(script).unwrap(),expected);}
}
#[test]
fn unicode_larger_than_the_read_buffer_and_invalid_utf8_keep_full_values() {
    let expected="界🙂".repeat(1000);
    let command=format!("printf '%s' '{}'",expected);
    // Exceeds the fixed 4096-byte read buffer; kernel segmentation itself is not asserted.
    assert_eq!(shell(&command).unwrap(),expected);
    assert_eq!(shell("printf '\\377'").unwrap(),"\u{fffd}");
    assert_eq!(shell("printf '\\303'; sleep 0.05; printf '\\251'").unwrap(),"é");
}
#[test]
fn combined_stream_limit_refuses_whole_output_without_truncation() {
    assert_eq!(shell(&format!("yes o | head -c {}; printf ee >&2",RAW-1)),Err(Failure::OutputLimit));
    assert_eq!(shell(&format!("head -c {} /dev/zero",RAW)).unwrap().len(),RAW);
}
#[test]
fn a_silent_command_is_not_eof_before_the_actual_child_finishes() {
    let start=std::time::Instant::now();assert_eq!(shell("sleep 0.05").unwrap(),"");
    assert!(start.elapsed()>=Duration::from_millis(40));
}
