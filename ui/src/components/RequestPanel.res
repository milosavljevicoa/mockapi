@react.component
let make = (
  ~requests: array<Types.request>,
  ~activeRequestId: option<string>,
  ~activeChannel: option<string>,
  ~onSelect: Types.request => unit,
  ~onRefresh: unit => unit,
) => {
  <div className="flex flex-col h-full bg-bg-panel border-r border-border w-72 flex-shrink-0">
    <div className="flex items-center justify-between px-3 py-2 border-b border-border flex-shrink-0">
      <span className="text-xs font-semibold uppercase tracking-wider text-text-sec">
        {"Requests"->React.string}
      </span>
      <button
        className="text-xs text-text-sec hover:text-text-pri cursor-pointer focus:outline-none"
        onClick={_ => onRefresh()}>
        {"Refresh"->React.string}
      </button>
    </div>
    {switch activeChannel {
    | None =>
      <div className="flex flex-1 flex-col items-center justify-center gap-2 text-text-muted">
        <div className="text-2xl"> {"⬡"->React.string} </div>
        <div className="text-xs"> {"Select a channel"->React.string} </div>
      </div>
    | Some(slug) =>
      requests->Belt.Array.length === 0
        ? <div className="flex flex-1 flex-col items-center justify-center gap-2 text-text-muted">
            <div className="text-2xl"> {"📭"->React.string} </div>
            <div className="text-xs"> {"No requests yet"->React.string} </div>
          </div>
        : <div className="flex-1 overflow-y-auto">
            {requests->Belt.Array.map(req => {
              let isActive = activeRequestId === Some(req.id)
              let entryClass =
                "flex items-center px-3 py-2 text-sm cursor-pointer border-b border-border " ++
                (isActive
                  ? "bg-bg-hover text-text-pri"
                  : "text-text-sec hover:bg-bg-hover hover:text-text-pri")
              let displayPath = Utils.stripSlugPrefix(slug, req.path)
              <div key={req.id} className={entryClass} onClick={_ => onSelect(req)}>
                <span
                  className={Utils.methodColorClass(req.method) ++ " text-xs font-bold px-1.5 py-0.5 rounded flex-shrink-0"}>
                  {req.method->React.string}
                </span>
                <span className="ml-2 flex-1 truncate font-mono text-xs">
                  {displayPath->React.string}
                </span>
                <span className="ml-2 flex-shrink-0 text-xs text-text-sec">
                  {Utils.fmtTimestamp(req.receivedAt)->React.string}
                </span>
              </div>
            })->React.array}
          </div>
    }}
  </div>
}
