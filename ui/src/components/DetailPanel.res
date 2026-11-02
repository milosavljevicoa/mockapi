type bodyTab = Pretty | Raw

@react.component
let make = (
  ~request: option<Types.request>,
  ~activeChannel: option<string>,
  ~onEditResponse: Types.request => unit,
) => {
  let (activeTab, setActiveTab) = React.useState(() => Pretty)

  // activeChannel is part of the component contract (spec-04) — reserved for future
  // slug-stripping of the path display. Suppress the unused-variable warning.
  let _ = activeChannel

  // Reset body tab to Pretty whenever the selected request changes,
  // so the user always sees the formatted view on first open.
  React.useEffect1(() => {
    setActiveTab(_ => Pretty)
    None
  }, [request->Belt.Option.mapWithDefault("", r => r.id)])

  switch request {
  | None =>
    <div className="flex flex-col h-full items-center justify-center gap-2 text-text-muted">
      <div className="text-2xl"> {"⬡"->React.string} </div>
      <div className="text-sm"> {"Select a request"->React.string} </div>
    </div>

  | Some(req) =>
    let decodedBody = Utils.decodeBody(req.body)
    let hasBody = Js.String2.trim(decodedBody) !== ""
    let decodedResponseBody = Utils.decodeBody(req.responseBody)

    <div className="flex flex-col h-full bg-bg-base overflow-y-auto scrollbar-thin">
      // ── A. Overview grid ─────────────────────────────────────────────────
      <div className="px-4 py-3 border-b border-border flex flex-col gap-1.5">
        <div className="flex items-center gap-2 flex-wrap">
          <span
            className={Utils.methodColorClass(
              req.method,
            ) ++ " text-xs font-bold px-1.5 py-0.5 rounded"}>
            {req.method->React.string}
          </span>
          <span className="font-mono text-xs text-text-sec break-all">
            {req.path->React.string}
          </span>
        </div>
        <div className="flex gap-4 text-xs text-text-muted">
          <span> {Utils.fmtTimestamp(req.receivedAt)->React.string} </span>
          <span> {Utils.fmtSize(Js.String2.length(req.body))->React.string} </span>
        </div>
      </div>
      // ── B. Headers table ─────────────────────────────────────────────────
      <div className="py-3 border-b border-border">
        <div className="text-xs font-semibold text-text-muted uppercase tracking-wide px-4 py-2">
          {"Headers"->React.string}
        </div>
        <table className="w-full text-sm">
          <thead>
            <tr>
              <th className="text-text-muted font-medium px-4 py-1.5 text-left">
                {"Name"->React.string}
              </th>
              <th className="text-text-muted font-medium px-4 py-1.5 text-left">
                {"Value"->React.string}
              </th>
            </tr>
          </thead>
          <tbody>
            {Js.Dict.entries(req.headers)->Belt.Array.length === 0
              ? <tr>
                  <td className="text-text-sec px-4 py-1.5 font-mono text-xs break-all" colSpan={2}>
                    {"\xe2\x80\x94"->React.string}
                  </td>
                </tr>
              : Js.Dict.entries(req.headers)
                ->Belt.Array.map(((k, v)) =>
                  <tr key={k}>
                    <td className="text-text-sec px-4 py-1.5 font-mono text-xs break-all">
                      {k->React.string}
                    </td>
                    <td className="text-text-sec px-4 py-1.5 font-mono text-xs break-all">
                      {v->React.string}
                    </td>
                  </tr>
                )
                ->React.array}
          </tbody>
        </table>
      </div>
      // ── C. Query params table ─────────────────────────────────────────────
      <div className="py-3 border-b border-border">
        <div className="text-xs font-semibold text-text-muted uppercase tracking-wide px-4 py-2">
          {"Query"->React.string}
        </div>
        <table className="w-full text-sm">
          <thead>
            <tr>
              <th className="text-text-muted font-medium px-4 py-1.5 text-left">
                {"Name"->React.string}
              </th>
              <th className="text-text-muted font-medium px-4 py-1.5 text-left">
                {"Value"->React.string}
              </th>
            </tr>
          </thead>
          <tbody>
            {Js.Dict.entries(req.query)->Belt.Array.length === 0
              ? <tr>
                  <td className="text-text-sec px-4 py-1.5 font-mono text-xs break-all" colSpan={2}>
                    {"\xe2\x80\x94"->React.string}
                  </td>
                </tr>
              : Js.Dict.entries(req.query)
                ->Belt.Array.map(((k, v)) =>
                  <tr key={k}>
                    <td className="text-text-sec px-4 py-1.5 font-mono text-xs break-all">
                      {k->React.string}
                    </td>
                    <td className="text-text-sec px-4 py-1.5 font-mono text-xs break-all">
                      {v->React.string}
                    </td>
                  </tr>
                )
                ->React.array}
          </tbody>
        </table>
      </div>
      // ── D. Body pane (only when decoded body is non-empty) ────────────────
      {hasBody
        ? <div className="py-3 border-b border-border">
            <div
              className="text-xs font-semibold text-text-muted uppercase tracking-wide px-4 py-2">
              {"Body"->React.string}
            </div>
            <div className="flex gap-4 px-4 pt-2">
              <button
                className={"text-xs pb-1.5 " ++ (
                  activeTab === Pretty
                    ? "border-b-2 border-accent text-text-pri"
                    : "text-text-muted hover:text-text-sec"
                )}
                onClick={_ => setActiveTab(_ => Pretty)}>
                {"Pretty"->React.string}
              </button>
              <button
                className={"text-xs pb-1.5 " ++ (
                  activeTab === Raw
                    ? "border-b-2 border-accent text-text-pri"
                    : "text-text-muted hover:text-text-sec"
                )}
                onClick={_ => setActiveTab(_ => Raw)}>
                {"Raw"->React.string}
              </button>
            </div>
            {activeTab === Pretty
              ? // Safety: highlightJson HTML-escapes all content via escHtml before wrapping
                // in <span> tags. dangerouslySetInnerHTML is safe here — no raw user content
                // reaches the DOM unescaped.
                <div
                  className="font-mono text-xs text-text-sec bg-bg-raised p-4 overflow-x-auto whitespace-pre"
                  dangerouslySetInnerHTML={"__html": Utils.highlightJson(decodedBody)}
                />
              : <pre className="font-mono text-xs text-text-sec bg-bg-raised p-4 overflow-x-auto">
                  {decodedBody->React.string}
                </pre>}
          </div>
        : React.null}
      // ── E. Response section ───────────────────────────────────────────────
      <div className="py-3">
        <div className="text-xs font-semibold text-text-muted uppercase tracking-wide px-4 py-2">
          {"Response"->React.string}
        </div>
        <div className="py-3 flex flex-col gap-2">
          <div className="px-4 flex items-center justify-between">
            <span className="text-xs text-text-muted">
              {"Status: "->React.string}
              <span className="font-mono text-text-sec">
                {string_of_int(req.responseStatus)->React.string}
              </span>
            </span>
            <button
              className="text-xs px-3 py-1.5 bg-accent text-white rounded hover:opacity-90"
              onClick={_ => onEditResponse(req)}>
              {"Edit response"->React.string}
            </button>
          </div>
          {decodedResponseBody !== ""
            ? <pre className="font-mono text-xs text-text-sec bg-bg-raised p-4 overflow-x-auto">
                {decodedResponseBody->React.string}
              </pre>
            : React.null}
        </div>
      </div>
    </div>
  }
}
