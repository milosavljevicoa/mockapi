// Clipboard writeText is not in the @rescript/react bindings, so we bind it
// directly. The promise is fire-and-forget here — copy errors are silently
// ignored because a failed clipboard write isn't a fatal UX problem.
@val external writeToClipboard: string => promise<unit> = "navigator.clipboard.writeText"

// focus() is not exposed by @rescript/react on Dom.element; casting via
// domElementToObj gives us an open object so we can call .focus() on it.
@send external focusEl: ({..}) => unit = "focus"

// window.location.origin gives the protocol+host, matching what a webhook
// caller would see regardless of dev vs. production deployment.
@val external locationOrigin: string = "window.location.origin"

type phase =
  | Creating
  | Success(string) // string = the full webhook URL

@react.component
let make = (~onClose: unit => unit, ~onCreated: Types.channel => unit) => {
  let (inputValue, setInputValue) = React.useState(() => "")
  let (error, setError) = React.useState(() => None)
  let (phase, setPhase) = React.useState(() => Creating)

  let inputRef = React.useRef(Js.Nullable.null)

  // Auto-focus the slug input on mount so the user can type immediately.
  React.useEffect0(() => {
    switch inputRef.current->Js.Nullable.toOption {
    | Some(el) => el->ReactDOM.domElementToObj->focusEl
    | None => ()
    }
    None
  })

  let handleCreate = async () => {
    let slug = Js.String2.trim(inputValue)
    if slug === "" {
      setError(_ => Some("Channel name cannot be empty"))
    } else {
      switch await Api.createChannel(slug) {
      | Ok(channel) =>
        let webhookUrl = locationOrigin ++ "/" ++ channel.slug
        // Notify parent immediately so it can update its channel list / select
        // the new channel, then transition this modal to the Success phase.
        onCreated(channel)
        setPhase(_ => Success(webhookUrl))
        setError(_ => None)
      | Error(e) => setError(_ => Some(e))
      }
    }
  }

  let handleCopyUrl = (url: string) => {
    let _ = writeToClipboard(url)
  }

  // Shared backdrop — renders in both phases.
  let backdrop =
    <div className="fixed inset-0 z-40 bg-black/50 flex items-center justify-center">
      <div
        className="bg-bg-raised border border-border rounded-lg p-6 w-full max-w-lg shadow-xl z-50"
        onClick={e => ReactEvent.Mouse.stopPropagation(e)}>
        {switch phase {
        | Creating =>
          <>
            <h2 className="text-base font-semibold text-text-pri mb-4">
              {"New Channel"->React.string}
            </h2>
            <div className="mb-4">
              <label className="block text-xs text-text-sec mb-1">
                {"Channel slug"->React.string}
              </label>
              <input
                ref={ReactDOM.Ref.domRef(inputRef)}
                type_="text"
                placeholder="my-channel"
                value=inputValue
                onChange={e => setInputValue(_ => ReactEvent.Form.target(e)["value"])}
                onKeyDown={e =>
                  // Allow Enter to submit — avoids requiring a mouse click.
                  if ReactEvent.Keyboard.key(e) === "Enter" {
                    let _ = handleCreate()
                  }}
                className="w-full bg-bg-panel border border-border rounded px-3 py-2 text-text-pri text-sm font-mono focus:outline-none focus:border-accent"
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
                  let _ = handleCreate()
                }}>
                {"Create"->React.string}
              </button>
            </div>
          </>
        | Success(url) =>
          <>
            <h2 className="text-base font-semibold text-text-pri mb-4">
              {"Channel created!"->React.string}
            </h2>
            <p className="text-xs text-text-sec mb-2"> {"Webhook URL"->React.string} </p>
            <input
              type_="text"
              readOnly=true
              value=url
              className="w-full bg-bg-panel border border-border rounded px-3 py-2 text-text-pri text-sm font-mono focus:outline-none mb-4"
              onFocus={e => ReactEvent.Focus.target(e)["select"](.)}
            />
            <div className="flex justify-end gap-2">
              <button
                className="px-4 py-2 bg-bg-hover text-text-sec rounded text-sm hover:text-text-pri"
                onClick={_ => handleCopyUrl(url)}>
                {"Copy URL"->React.string}
              </button>
              <button
                className="px-4 py-2 bg-accent text-white rounded text-sm hover:opacity-90"
                onClick={_ => onClose()}>
                {"Done"->React.string}
              </button>
            </div>
          </>
        }}
      </div>
    </div>

  backdrop
}
