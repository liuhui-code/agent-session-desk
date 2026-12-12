// ASD original MIT. One in-flight observation per admitted format worker.
use crate::format::eval_frame::Frame;
use crate::format_context::Context;
use crate::format_task::State;
use crate::wire_record::Error;
use std::sync::{Arc, mpsc};
pub enum Read {
    Variable(String, bool), Option(String), Shorthand(u8), Search,
    Cache(String, String), Validate,
    NativeFinish { hint: Option<Option<Arc<std::sync::atomic::AtomicBool>>>, settle: bool },
}
pub enum Value { Native(Box<crate::format_native::Snapshot>), Text(Option<String>), Search(Arc<std::sync::Mutex<vt100::Parser>>, u16, u16), Unit }
pub struct Reply { pub value: Value, pub _state: Arc<State> }
pub struct Query { pub frame: Frame, pub window: usize, pub read: Read,
    pub reply: mpsc::SyncSender<Result<Reply, Error>>, pub state: Arc<State> }
impl Query {
    pub fn serve(mut self, app: &mut crate::types::AppState) -> bool {
        let mut dirty = false;
        let result = (|| {
            self.state.valid(app)?;
            if self.frame.client.is_some_and(|id| !app.client_registry.contains_key(&id)) {
                return Err(crate::format_task::error("target-changed"));
            }
            if matches!(self.read, Read::Validate) { return Ok(Value::Unit); }
            if self.state.topology.windows.get(self.window).is_none() {
                if matches!(self.read, Read::Search) { return Ok(Value::Unit); }
                if matches!(self.read, Read::Shorthand(b'P' | b'D' | b'T')) { return Ok(Value::Text(Some(String::new()))); }
            }
            let (wi, pane) = self.state.topology.resolve(app, self.window, self.frame.pane)?;
            self.frame.pane = pane;
            if matches!(self.read, Read::Shorthand(b'P' | b'D' | b'T')) {
                let old = &self.state.topology.windows[self.window];
                self.frame.pane = self.state.topology.resolve(app, self.window, old.tiled_active)?.1;
            }
            let _origin = self.state.witness.observe();
            let scope = crate::format_budget::Scope::enter()?;
            let title = matches!(&self.read, Read::Variable(name, _) if name == "pane_title")
                || matches!(self.read, Read::Shorthand(b'T'));
            if title && app.allow_set_title {
                let id = self.frame.pane.and_then(|p| crate::tree::get_nth_pane(&app.windows[wi].root, p)).map(|p| p.id);
                if let Some(p) = id.and_then(|id| crate::tree::find_pane_mut_by_id_global(app, id)) {
                    if !p.dead && !p.title_locked {
                        let text = crate::format_lock::acquire(&p.term).ok().and_then(|parser| {
                            let text = parser.screen().title();
                            (!text.is_empty() && crate::format_budget::allocation(text.len())).then(|| text.to_string())
                        });
                        if let Some(text) = text { if p.title != text { p.title = text; dirty = true; } }
                    }
                }
            }
            let search_position = if matches!(self.read, Read::Search) {
                let old = &self.state.topology.windows[self.window];
                match old.tiled_active { Some(at) => self.state.topology.resolve(app, self.window, Some(at))?.1, None => None }
            } else { None };
            let value = self.frame.run(|| Ok::<_, Error>(match self.read {
                Read::Variable(name, client) => match crate::format_native::Kind::named(&name) {
                    Some(kind) => crate::format_native::capture(app, wi, pane, kind)?,
                    None => Value::Text(app.variable(&name, wi, client)),
                },
                Read::Option(name) => Value::Text(app.option(&name)),
                Read::Shorthand(code) => {
                    let text = match code {
                        b'P' => app.variable("pane_index", wi, true).unwrap_or_default(),
                        b'D' => app.variable("pane_id", wi, true).unwrap_or_default(),
                        b'T' => {
                            let title = app.variable("pane_title", wi, true).unwrap_or_default();
                            if title.is_empty() { app.shorthand(b'H', wi) } else { title }
                        }
                        _ => app.shorthand(code, wi),
                    };
                    Value::Text(Some(text))
                }
                Read::Search => {
                    // Match the original C modifier's active-pane policy.
                    let p = search_position.and_then(|at| crate::tree::get_nth_pane(&app.windows[wi].root, at));
                    match p { Some(p) => Value::Search(p.term.clone(), p.last_rows, p.last_cols), None => Value::Unit }
                }
                Read::Cache(command, value) => {
                    // Best-effort cache, as before; bounded new updates only.
                    if let Ok(mut cache) = app.format_shell_cache.try_lock() {
                        let bytes: usize = cache.iter().map(|(k, v)| k.capacity().saturating_add(v.value.capacity())).sum();
                        if cache.len() < 64 && cache.capacity() <= 128 && bytes <= 128 * 1024
                            && command.len() + value.len() <= 128 * 1024 {
                            cache.insert(command, crate::types::ShellEntry { at: std::time::Instant::now(), value, running: false });
                            dirty = true;
                        }
                    }
                    Value::Unit
                }
                Read::NativeFinish { hint, settle } => {
                    if let Some(hint) = hint { crate::format_native::finish(app, wi, pane, &hint, settle)?; }
                    Value::Unit
                }
                Read::Validate => Value::Unit,
            }))?;
            match value {
                Value::Text(Some(value)) => Ok(Value::Text(Some(scope.finish_value(value)?))),
                other => { scope.finish_value(String::new())?; Ok(other) }
            }
        })();
        let result = result.map(|value| Reply { value, _state: self.state.clone() });
        let _ = self.reply.try_send(result);
        dirty
    }
}
