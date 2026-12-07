// ASD original MIT. Differential public interpolation semantics, not source reuse.
#[test]
fn replacement_matches_fixed_regex_for_named_numbered_optional_and_invalid_refs() {
    let re = regex::Regex::new(r"(?P<name>a+)(?P<optional>b)?").unwrap();
    let atoms = ["", "x", "$", "$$", "$0", "$1", "$name", "$1a", "${1}a",
        "${name}", "${optional}", "${missing}", "${}", "${unterminated", "$🙂",
        "${1+}", "${+1}", "$999999999999999999999999999999999", "界🙂"];
    for value in ["", "no match", "aa", "prefix aa suffix", "界aab🙂aa"] {
        for left in atoms { for right in atoms {
            let replacement = format!("{}{}", left, right);
            let expected = re.replace(value, replacement.as_str());
            let scope = crate::format_budget::Scope::enter().unwrap();
            let actual = super::first(&re, value, &replacement);
            assert_eq!(scope.finish(actual).unwrap(), expected,
                "value={:?} replacement={:?}", value, replacement);
        }}
    }
}

#[test]
fn over_budget_expansion_never_allocates_a_success_prefix_and_scope_recovers() {
    let re = regex::Regex::new("(a+)").unwrap();
    let value = "a".repeat(4096);
    let replacement = "$1".repeat(128);
    let scope = crate::format_budget::Scope::enter().unwrap();
    let (result, largest) = crate::wire_json::allocation_probe::measure(|| {
        super::first(&re, &value, &replacement)
    });
    assert!(scope.finish(result).is_err());
    assert!(largest <= 65536, "unpaid expansion: {}", largest);
    let scope = crate::format_budget::Scope::enter().unwrap();
    assert_eq!(scope.finish(super::first(&re, "a", "public 界")).unwrap(), "public 界");
}
