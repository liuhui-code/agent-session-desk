// ASD original MIT. A provider with no AppState, native handle, parser or shell.
use super::Context;
use std::cell::RefCell;
#[derive(Default)]
struct Probe { events: RefCell<Vec<String>> }
impl Context for Probe {
    fn active_idx(&self) -> usize { 0 }
    fn real_active_idx(&self) -> usize { 0 }
    fn window_count(&self) -> usize { 2 }
    fn pane_count(&self, _: usize) -> usize { 3 }
    fn find_pane(&self, id: usize) -> Option<(usize, usize)> { (id == 77).then_some((1, 2)) }
    fn clients(&self) -> Vec<u64> { vec![11, 12] }
    fn variable(&self, name: &str, window: usize, _: bool) -> Option<String> {
        let frame = crate::format::eval_frame::capture();
        match name {
            "name" => Some(format!("w{}p{}", window, frame.pane.unwrap_or(0))),
            "client_name" => Some(format!("client{}", frame.client.unwrap_or(0))),
            "empty" => Some(String::new()),
            _ => None,
        }
    }
    fn option(&self, name: &str) -> Option<String> {
        (name == "@nested").then(|| "nested:#(indirect):#{name}".into())
    }
    fn shorthand(&self, code: u8, window: usize) -> String {
        match code { b'I' => window.to_string(), b'W' => format!("window{}", window), _ => "public".into() }
    }
    fn shell(&self, command: &str, _window: usize) -> String {
        self.events.borrow_mut().push(command.into());
        if command == "literal" { return "#{name}|#(must-not-run)".into(); }
        format!("result:{}", command)
    }
    fn search(&self, value: &str, _: bool, _: bool, _: usize) -> String {
        self.events.borrow_mut().push(format!("search:{}", value)); "7".into()
    }
}

#[test]
fn lazy_branch_and_indirect_expansion_keep_one_execution_and_original_order() {
    let probe = Probe::default();
    let format = "#{?#{==:1,1},#(yes),#(must-not-run)}|#{E:@nested}|#{C:public}";
    let scope = crate::format_budget::Scope::enter().unwrap();
    let value = crate::format::expand_format(format, &probe);
    assert_eq!(scope.finish(value).unwrap(), "result:yes|nested:result:indirect:w0p0|7");
    assert_eq!(&*probe.events.borrow(), &["yes", "indirect", "search:public"]);
}

#[test]
fn loops_and_targets_evaluate_without_borrowing_any_native_state() {
    let probe = Probe::default();
    assert_eq!(crate::format::expand_format("#{W:#I:#W}", &probe), "0:window0 1:window1");
    assert_eq!(crate::format::expand_format("#{P:#{name}}", &probe), "w0p0 w0p1 w0p2");
    assert_eq!(crate::format::format_list_panes(&probe, "#{name}", 1), "w1p0\nw1p1\nw1p2");
    assert_eq!(crate::format::expand_format_for_pane_by_id("#{name}", &probe, 77), "w1p2");
    assert_eq!(crate::format::format_list_clients(&probe, "#{client_name}", None), "client11\nclient12\n");
    assert_eq!(crate::format::expand_format("#{b:empty}|#{b:unknown}", &probe), "|unknown");
}

#[test]
fn frame_restores_nested_flags_on_return_and_unwind() {
    use crate::format::eval_frame::{capture, Frame};
    let before = capture();
    let outer = Frame { pane: Some(2), buffer: Some(3), named_buffer: Some("public".into()),
        client: Some(11), untimed: true, sessionless: true, asynchronous: true };
    outer.run(|| {
        let frame = capture();
        assert_eq!((frame.pane, frame.client), (Some(2), Some(11)));
        assert_eq!(frame.named_buffer.as_deref(), Some("public"));
        assert!(frame.untimed && frame.sessionless && frame.asynchronous);
        let mut inner = capture(); inner.pane = Some(4); inner.sessionless = false;
        let result = std::panic::catch_unwind(|| inner.run(|| panic!("public synthetic unwind")));
        assert!(result.is_err());
        assert_eq!(capture().pane, Some(2));
        assert!(capture().sessionless);
    });
    let after = capture();
    assert_eq!((after.pane, after.buffer, after.client), (before.pane, before.buffer, before.client));
    assert_eq!(after.named_buffer, before.named_buffer);
    assert_eq!((after.untimed, after.sessionless), (before.untimed, before.sessionless));
    assert_eq!(after.asynchronous, before.asynchronous);
}

#[test]
fn existing_nested_shared_and_mutable_borrows_keep_read_only_evaluation() {
    let probe = Probe::default();
    assert_eq!(crate::format::expand_format("#{name}", &&probe), "w0p0");
    let mut probe = Probe::default();
    let borrowed = &mut probe;
    assert_eq!(crate::format::expand_format("#{name}", &borrowed), "w0p0");
    assert!(probe.events.borrow().is_empty());
}

#[test]
fn shell_text_is_literal_and_equal_occurrences_are_not_deduplicated() {
    let probe = Probe::default();
    assert_eq!(crate::format::expand_format("#(literal)", &probe), "#{name}|#(must-not-run)");
    assert_eq!(&*probe.events.borrow(), &["literal"]);
    assert_eq!(crate::format::expand_format("#(repeat)|#(repeat)", &probe), "result:repeat|result:repeat");
    assert_eq!(&*probe.events.borrow(), &["literal", "repeat", "repeat"]);
}

#[test]
fn oversized_frame_name_fails_before_clone_or_any_following_shell_operation() {
    use crate::format::eval_frame::capture;
    let mut source = capture();
    source.named_buffer = Some("p".repeat(crate::format_budget::STRING + 1));
    source.run(|| {
        let probe = Probe::default();
        let scope = crate::format_budget::Scope::enter().unwrap();
        let (frame, largest) = crate::wire_json::allocation_probe::measure(capture);
        assert!(frame.named_buffer.is_none());
        assert!(largest <= crate::format_budget::STRING);
        let value = crate::format::expand_format("#(must-not-run)", &probe);
        assert!(scope.finish(value).is_err());
        assert!(probe.events.borrow().is_empty());
    });
}
