@react.component
let make = (
  ~channels: array<Types.channel>,
  ~activeChannel: option<string>,
  ~onSelect: string => unit,
  ~onMenuClick: (~slug: string, ~x: int, ~y: int) => unit,
) => {
  <div className="flex flex-col h-full bg-bg-panel border-r border-border w-56 flex-shrink-0">
    <div className="px-3 py-2 text-xs font-semibold uppercase tracking-wider text-text-sec border-b border-border">
      {"Channels"->React.string}
    </div>
    {channels->Belt.Array.length === 0
      ? <div className="flex flex-1 flex-col items-center justify-center gap-2 text-text-muted">
          <div className="text-2xl"> {"⬡"->React.string} </div>
          <div className="text-xs"> {"No channels yet"->React.string} </div>
        </div>
      : <div className="flex-1 overflow-y-auto">
          {channels->Belt.Array.map(ch => {
            let isActive = activeChannel === Some(ch.slug)
            let entryClass =
              "flex items-center justify-between px-3 py-2 text-sm cursor-pointer " ++
              (isActive
                ? "bg-bg-hover text-text-pri"
                : "text-text-sec hover:bg-bg-hover hover:text-text-pri")
            <div key={ch.slug} className={entryClass} onClick={_ => onSelect(ch.slug)}>
              <span className="truncate"> {ch.slug->React.string} </span>
              <button
                className="ml-1 flex-shrink-0 px-1 text-text-sec hover:text-text-pri focus:outline-none"
                onClick={e => {
                  // Prevent the click from bubbling to the row's onSelect handler.
                  ReactEvent.Mouse.stopPropagation(e)
                  onMenuClick(
                    ~slug=ch.slug,
                    ~x=ReactEvent.Mouse.pageX(e),
                    ~y=ReactEvent.Mouse.pageY(e),
                  )
                }}>
                {"⋮"->React.string}
              </button>
            </div>
          })->React.array}
        </div>}
  </div>
}
