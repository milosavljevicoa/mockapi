// Entry point: mount the React app into the #root div injected by index.html.
// ReactDOM.querySelector is available in @rescript/react v0.13.
switch ReactDOM.querySelector("#root") {
| None => () // #root missing — nothing to mount (should never happen in production)
| Some(container) =>
  let root = ReactDOM.Client.createRoot(container)
  ReactDOM.Client.Root.render(root, <App />)
}
