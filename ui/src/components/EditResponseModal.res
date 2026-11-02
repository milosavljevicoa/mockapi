@react.component
let make = (
  ~target: option<Types.request>,
  ~channelSlug: string,
  ~onClose: unit => unit,
  ~onSaved: Types.request => unit,
) => {
  let (statusInput, setStatusInput) = React.useState(() => "200")
  let (bodyInput, setBodyInput) = React.useState(() => "")
  let (error, setError) = React.useState(() => None)

  // Pre-populate fields whenever the target request changes.
  // RS11 uses array literal syntax [target] for the deps array.
  React.useEffect1(
    () => {
      switch target {
      | Some(req) =>
        setStatusInput(_ => string_of_int(req.responseStatus))
        setBodyInput(_ => Utils.decodeBody(req.responseBody))
        setError(_ => None)
      | None => ()
      }
      None
    },
    [target],
  )

  let handleSave = async () => {
    switch target {
    | None => ()
    | Some(req) =>
      switch int_of_string_opt(statusInput) {
      | None =>
        setError(_ => Some("Status must be a number between 100 and 599"))
      | Some(s) when s < 100 || s > 599 =>
        setError(_ => Some("Status must be a number between 100 and 599"))
      | Some(status) =>
        // Accept blank body (treated as empty string by the server), or valid JSON.
        // We guard here so the server never receives malformed JSON in the body field.
        let trimmed = Js.String2.trim(bodyInput)
        let bodyOk =
          trimmed === "" ||
          switch Js.Json.parseExn(bodyInput) {
          | _ => true
          | exception _ => false
          }
        if !bodyOk {
          setError(_ => Some("Response body must be valid JSON or empty"))
        } else {
          switch await Api.patchRequest(channelSlug, req.id, status, bodyInput) {
          | Ok(updated) =>
            setError(_ => None)
            onSaved(updated)
            onClose()
          | Error(e) => setError(_ => Some(e))
          }
        }
      }
    }
  }

  switch target {
  | None => React.null
  | Some(_) =>
    <div className="fixed inset-0 z-40 bg-black/50 flex items-center justify-center">
      <div
        className="bg-bg-raised border border-border rounded-lg p-6 w-full max-w-lg shadow-xl z-50"
        onClick={e => ReactEvent.Mouse.stopPropagation(e)}>
        <h2 className="text-base font-semibold text-text-pri mb-4">
          {"Edit Response"->React.string}
        </h2>
        <div className="mb-4">
          <label className="block text-xs text-text-sec mb-1">
            {"Status code"->React.string}
          </label>
          <input
            type_="text"
            value=statusInput
            onChange={e => setStatusInput(_ => ReactEvent.Form.target(e)["value"])}
            className="w-full bg-bg-panel border border-border rounded px-3 py-2 text-text-pri text-sm font-mono focus:outline-none focus:border-accent"
          />
        </div>
        <div className="mb-4">
          <label className="block text-xs text-text-sec mb-1">
            {"Response body (JSON or empty)"->React.string}
          </label>
          <textarea
            value=bodyInput
            onChange={e => setBodyInput(_ => ReactEvent.Form.target(e)["value"])}
            rows=8
            className="w-full bg-bg-panel border border-border rounded px-3 py-2 text-text-pri text-sm font-mono focus:outline-none focus:border-accent resize-none"
          />
        </div>
        {switch error {
        | None => React.null
        | Some(msg) =>
          <p className="text-red-400 text-sm mb-3"> {msg->React.string} </p>
        }}
        <div className="flex justify-end gap-2">
          <button
            className="px-4 py-2 bg-bg-hover text-text-sec rounded text-sm hover:text-text-pri"
            onClick={_ => onClose()}>
            {"Cancel"->React.string}
          </button>
          <button
            className="px-4 py-2 bg-accent text-white rounded text-sm hover:opacity-90"
            onClick={_ => {
              let _ = handleSave()
            }}>
            {"Save"->React.string}
          </button>
        </div>
      </div>
    </div>
  }
}
