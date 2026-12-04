// ASD original MIT. Paid input ingress and immutable source ownership.
use crate::input_observation::{self, Phase};
use crate::input_operation::{Effects, Input};
use crate::input_origin::{Admission, Failure, Origin};
use crate::types::{AppState, CtrlReq, TempTarget};

pub struct Request {
    input: Input,
    target: Option<TempTarget>,
    admission: Admission,
}
pub fn wrap(origin: &Origin, target: &Option<TempTarget>, input: Input) -> Result<CtrlReq, Input> {
    let bytes = input
        .retained()
        .and_then(|n| n.checked_add(std::mem::size_of::<Request>()))
        .and_then(|n| {
            n.checked_add(
                target
                    .as_ref()
                    .and_then(|t| t.win_name.as_ref())
                    .map_or(0, |n| n.capacity()),
            )
        });
    let Some(admission) = bytes.and_then(|n| origin.admit(n)) else {
        if bytes.is_none() {
            origin.fail(Failure::Queue)
        }
        return Err(input);
    };
    Ok(CtrlReq::OwnedInput(Box::new(Request {
        input,
        target: target.clone(),
        admission,
    })))
}
pub fn unpack(req: CtrlReq) -> (CtrlReq, Option<Admission>, Option<TempTarget>) {
    match req {
        CtrlReq::OwnedInput(req) => {
            let Request {
                input,
                target,
                admission,
            } = *req;
            (CtrlReq::Input(input), Some(admission), target)
        }
        other => (other, None, None),
    }
}
pub fn normalize(req: CtrlReq) -> CtrlReq {
    match Input::from_request(req) {
        Ok(input) => CtrlReq::Input(input),
        Err(other) => other,
    }
}
pub fn execute(app: &mut AppState, input: Input) -> Result<Effects, input_observation::Failure> {
    input_observation::run(|| input.perform(app))
}
pub fn fail(
    admission: Option<&Admission>,
    failure: input_observation::Failure,
    app: &mut AppState,
) {
    let kind = if failure.phase == Phase::Admission {
        Failure::Queue
    } else {
        Failure::Write
    };
    if let Some(admission) = admission {
        admission.origin().fail(kind)
    } else {
        // Unowned native/CONTROL commands retain their old fire-and-forget
        // response limit, but no I/O error can exit the entire backend here.
        app.status_message = Some((kind.record().to_string(), std::time::Instant::now(), None));
    }
}
