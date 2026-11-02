// ── DOM event listener externals ─────────────────────────────────────────────
// Using bind-form externals rather than %raw so the compiler can track the
// function references — essential for removeEventListener to match exactly.
@val external addDocListener: (string, 'a => unit) => unit = "document.addEventListener"
@val external removeDocListener: (string, 'a => unit) => unit = "document.removeEventListener"

@val external locationOrigin: string = "window.location.origin"
@val external writeToClipboard: string => promise<unit> = "navigator.clipboard.writeText"

// ── Overlay state type ────────────────────────────────────────────────────────
// Defined at module level so it can be referenced both in the useState type
// annotation and in the callbacks without a local alias.
type contextMenuState = {slug: string, x: int, y: int}

// ── Reducer (pure, outside component) ────────────────────────────────────────
let reducer = (state: Types.appState, action: Types.action): Types.appState =>
  switch action {
  | SetChannels(channels) => {
      channels,
      requests: [],
      activeChannel: None,
      activeRequestId: None,
    }
  | SetRequests(requests) => {...state, requests, activeRequestId: None}
  | SelectChannel(slug) => {
      ...state,
      activeChannel: Some(slug),
      requests: [],
      activeRequestId: None,
    }
  | SelectRequest(id) => {...state, activeRequestId: Some(id)}
  | AddChannel(channel) => {
      ...state,
      channels: Belt.Array.concat(state.channels, [channel]),
    }
  | ClearRequests => {...state, requests: [], activeRequestId: None}
  | UpdateRequest(updated) => {
      ...state,
      requests: state.requests->Belt.Array.map(r => r.id === updated.id ? updated : r),
    }
  }

// ── Component ─────────────────────────────────────────────────────────────────
@react.component
let make = () => {
  let (state, dispatch) = React.useReducer(reducer, Types.initialState)

  // Overlay state kept separate from global data — these are purely ephemeral
  // UI concerns that don't need to survive re-renders in any persistent way.
  let (modalOpen, setModalOpen) = React.useState(() => false)
  let (editTarget, setEditTarget) = React.useState((): option<Types.request> => None)
  let (contextMenu, setContextMenu) = React.useState((): option<contextMenuState> => None)

  // ── Initial data fetch ──────────────────────────────────────────────────
  React.useEffect0(() => {
    let fetch = async () => {
      switch await Api.fetchChannels() {
      | Ok(channels) => dispatch(SetChannels(channels))
      | Error(_) => () // TODO: surface fetch errors in a future spec
      }
    }
    let _ = fetch()
    None
  })

  // ── Fetch requests when active channel changes ──────────────────────────
  React.useEffect1(() => {
    switch state.activeChannel {
    | None => ()
    | Some(slug) =>
      let fetchReqs = async () => {
        switch await Api.fetchRequests(slug) {
        | Ok(requests) => dispatch(SetRequests(requests))
        | Error(_) => ()
        }
      }
      let _ = fetchReqs()
    }
    None
  }, [state.activeChannel])

  // ── Global keyboard + click listeners (dismiss overlays on Escape / click) ──
  React.useEffect0(() => {
    let handleKeydown = (e: Dom.keyboardEvent) => {
      // Obj.magic gives us property access without a full Dom.keyboardEvent binding.
      if (e->Obj.magic)["key"] === "Escape" {
        setModalOpen(_ => false)
        setEditTarget(_ => None)
        setContextMenu(_ => None)
      }
    }

    // Any click outside a portal closes the context menu; the menu itself
    // calls stopPropagation so clicks inside it don't bubble here.
    let handleClick = (_: Dom.mouseEvent) => {
      setContextMenu(_ => None)
    }

    addDocListener("keydown", handleKeydown)
    addDocListener("click", handleClick)

    // Return cleanup so React removes both listeners when the component unmounts.
    Some(
      () => {
        removeDocListener("keydown", handleKeydown)
        removeDocListener("click", handleClick)
      },
    )
  })

  // ── Callbacks ───────────────────────────────────────────────────────────
  let handleSelectChannel = (slug: string) => {
    dispatch(SelectChannel(slug))
  }

  let handleSelectRequest = (req: Types.request) => {
    dispatch(SelectRequest(req.id))
  }

  let handleMenuClick = (~slug: string, ~x: int, ~y: int) => {
    setContextMenu(_ => Some({slug, x, y}))
  }

  let handleCopyUrl = () => {
    switch contextMenu {
    | None => ()
    | Some({slug}) =>
      let _ = writeToClipboard(locationOrigin ++ "/" ++ slug)
    }
    setContextMenu(_ => None)
  }

  let handleClear = () => {
    switch contextMenu {
    | None => ()
    | Some({slug}) =>
      let clearReqs = async () => {
        switch await Api.clearRequests(slug) {
        | Ok(_) => dispatch(ClearRequests)
        | Error(_) => ()
        }
      }
      let _ = clearReqs()
    }
    setContextMenu(_ => None)
  }

  // Derive the active request object from ids so child panels get the full record.
  let activeRequest =
    state.activeRequestId->Belt.Option.flatMap(id =>
      state.requests->Belt.Array.getBy(r => r.id === id)
    )

  // ── Layout ──────────────────────────────────────────────────────────────
  <div className="flex flex-col h-screen overflow-hidden">
    <header
      className="bg-bg-panel border-b border-border h-11 flex items-center justify-between px-4 flex-shrink-0 z-10">
      <div className="font-mono text-sm font-semibold tracking-wider text-text-pri select-none">
        {"mock"->React.string}
        <span className="text-accent"> {"api"->React.string} </span>
      </div>
      <button
        className="px-3 py-1.5 bg-accent text-white text-xs font-medium rounded hover:opacity-90"
        onClick={_ => setModalOpen(_ => true)}>
        {"+ New Channel"->React.string}
      </button>
    </header>
    <div className="flex flex-1 overflow-hidden">
      <ChannelPanel
        channels={state.channels}
        activeChannel={state.activeChannel}
        onSelect={handleSelectChannel}
        onMenuClick={handleMenuClick}
      />
      <RequestPanel
        requests={state.requests}
        activeRequestId={state.activeRequestId}
        activeChannel={state.activeChannel}
        onSelect={handleSelectRequest}
        onRefresh={() => {
          // Re-trigger the channel effect by dispatching a no-op that keeps
          // activeChannel set, then re-fetching manually.
          switch state.activeChannel {
          | None => ()
          | Some(slug) =>
            let fetchReqs = async () => {
              switch await Api.fetchRequests(slug) {
              | Ok(requests) => dispatch(SetRequests(requests))
              | Error(_) => ()
              }
            }
            let _ = fetchReqs()
          }
        }}
      />
      <div className="flex-1 overflow-hidden">
        <DetailPanel
          request={activeRequest}
          activeChannel={state.activeChannel}
          onEditResponse={req => setEditTarget(_ => Some(req))}
        />
      </div>
    </div>
    {modalOpen
      ? <Modal
          onClose={() => setModalOpen(_ => false)}
          onCreated={channel => {
            dispatch(AddChannel(channel))
            // Auto-select the newly created channel for immediate usability.
            dispatch(SelectChannel(channel.slug))
            setModalOpen(_ => false)
          }}
        />
      : React.null}
    <EditResponseModal
      target={editTarget}
      channelSlug={state.activeChannel->Belt.Option.getWithDefault("")}
      onClose={() => setEditTarget(_ => None)}
      onSaved={req => {
        dispatch(UpdateRequest(req))
        setEditTarget(_ => None)
      }}
    />
    <ContextMenu
      slug={contextMenu->Belt.Option.mapWithDefault(None, cm => Some(cm.slug))}
      x={contextMenu->Belt.Option.mapWithDefault(0, cm => cm.x)}
      y={contextMenu->Belt.Option.mapWithDefault(0, cm => cm.y)}
      onCopyUrl={handleCopyUrl}
      onClear={handleClear}
      onClose={_ => setContextMenu(_ => None)}
    />
  </div>
}
