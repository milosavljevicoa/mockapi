type channel = {
  slug: string,
  createdAt: string,
}

type request = {
  id: string,
  method: string,
  path: string,
  headers: Js.Dict.t<string>,
  query: Js.Dict.t<string>,
  body: string,
  receivedAt: string,
  responseStatus: int,
  responseBody: string,
}

type appState = {
  channels: array<channel>,
  requests: array<request>,
  activeChannel: option<string>,
  activeRequestId: option<string>,
}

type action =
  | SetChannels(array<channel>)
  | SetRequests(array<request>)
  | SelectChannel(string)
  | SelectRequest(string)
  | AddChannel(channel)
  | ClearRequests
  | UpdateRequest(request)

let initialState: appState = {
  channels: [],
  requests: [],
  activeChannel: None,
  activeRequestId: None,
}
