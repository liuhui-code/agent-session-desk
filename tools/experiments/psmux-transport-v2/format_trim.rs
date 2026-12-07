// ASD original MIT. Borrow UTF-8 boundaries rather than allocating a rune array.
pub fn trim(value: &str, count: i32, marker: &str) -> String {
    let length = count.unsigned_abs() as usize;
    let selected = if count == 0 || value.chars().count() <= length {
        return copy(value);
    } else if count > 0 {
        &value[..value.char_indices().nth(length).expect("shorter prefix").0]
    } else {
        &value[value.char_indices().rev().nth(length - 1).expect("shorter suffix").0..]
    };
    let Some(size) = selected.len().checked_add(marker.len()) else {
        crate::format_budget::refuse(); return String::new();
    };
    if !crate::format_budget::allocation(size) { return String::new(); }
    let mut output = crate::format_text::Text::with_capacity(size);
    if count < 0 { output.push_str(marker); }
    output.push_str(selected);
    if count > 0 { output.push_str(marker); }
    output.into_string()
}
fn copy(value: &str) -> String {
    if crate::format_budget::allocation(value.len()) { value.to_string() }
    else { String::new() }
}

#[cfg(test)]
mod tests {
    #[test]
    fn rune_boundaries_markers_and_extreme_counts_keep_original_semantics() {
        for value in ["", "a", "界🙂e\u{301}", "a🐈界def"] {
            let chars: Vec<_> = value.chars().collect();
            for count in [i32::MIN, -8, -3, -1, 0, 1, 3, 8, i32::MAX] {
                for marker in ["", "...", "界🙂"] {
                    let length = count.unsigned_abs() as usize;
                    let expected = if count == 0 || chars.len() <= length { value.to_string() }
                        else if count > 0 { format!("{}{}", chars[..length].iter().collect::<String>(), marker) }
                        else { format!("{}{}", marker, chars[chars.len() - length..].iter().collect::<String>()) };
                    let scope = crate::format_budget::Scope::enter().unwrap();
                    assert_eq!(scope.finish(super::trim(value, count, marker)).unwrap(), expected);
                }
            }
        }
    }
}
