@react.component
let make = (
  ~slug: option<string>,
  ~x: int,
  ~y: int,
  ~onCopyUrl: unit => unit,
  ~onClear: unit => unit,
  ~onClose: unit => unit,
) => {
  switch slug {
  | None => React.null
  | Some(_) =>
    <>
      // Full-screen transparent backdrop — click anywhere outside the menu to dismiss.
      <div className="fixed inset-0 z-40" onClick={_ => onClose()} />
      <div
        className="fixed z-50 bg-bg-raised border border-border rounded shadow-lg py-1 min-w-32"
        style={
          // Position the menu at the cursor coordinates captured from the kebab-button click.
          {
            "top": string_of_int(y) ++ "px",
            "left": string_of_int(x) ++ "px",
          }->Obj.magic
        }
        onClick={e =>
          // Prevent clicks inside the menu from bubbling to the backdrop's onClose.
          ReactEvent.Mouse.stopPropagation(e)}>
        <button
          className="block w-full text-left px-4 py-2 text-sm text-text-pri hover:bg-bg-hover cursor-pointer"
          onClick={_ => onCopyUrl()}>
          {"Copy URL"->React.string}
        </button>
        <button
          className="block w-full text-left px-4 py-2 text-sm text-text-pri hover:bg-bg-hover cursor-pointer"
          onClick={_ => onClear()}>
          {"Clear requests"->React.string}
        </button>
      </div>
    </>
  }
}
