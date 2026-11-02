// Js.Fetch was removed from ReScript 11 stdlib. We bind directly to the
// browser fetch API via @val externals, which is the idiomatic RS11 approach.

// ── Fetch API externals ──────────────────────────────────────────────────────

type response
type requestInit

@val external fetch: string => promise<response> = "fetch"
@val external fetchWithInit: (string, requestInit) => promise<response> = "fetch"

// We construct RequestInit as a raw JS object; using %raw avoids a large
// external record definition for a one-off use.
external makeInit: {..} => requestInit = "%identity"

@send external json: response => promise<Js.Json.t> = "json"
@get external ok: response => bool = "ok"

// ── JSON decoding helpers ────────────────────────────────────────────────────

let getStr = (dict, key) =>
  switch Js.Dict.get(dict, key) {
  | Some(v) =>
    switch Js.Json.decodeString(v) {
    | Some(s) => Ok(s)
    | None => Error(`field "${key}" is not a string`)
    }
  | None => Error(`field "${key}" missing`)
  }

let getInt = (dict, key) =>
  switch Js.Dict.get(dict, key) {
  | Some(v) =>
    switch Js.Json.decodeNumber(v) {
    | Some(n) => Ok(int_of_float(n))
    | None => Error(`field "${key}" is not a number`)
    }
  | None => Error(`field "${key}" missing`)
  }

// Go serializes map[string][]string (headers, query) as {"Key": ["v1","v2"]}.
// We take the first element of each value array; missing field defaults to {}.
let getStrDict = (dict, key) =>
  switch Js.Dict.get(dict, key) {
  | None => Ok(Js.Dict.empty())
  | Some(v) =>
    switch Js.Json.decodeObject(v) {
    | None => Error(`field "${key}" is not an object`)
    | Some(obj) =>
      let out = Js.Dict.empty()
      Js.Dict.entries(obj)->Belt.Array.forEach(((k, jv)) => {
        // Value is either a plain string or a string[] — take first element.
        let s = switch Js.Json.decodeString(jv) {
        | Some(s) => Some(s)
        | None =>
          switch Js.Json.decodeArray(jv) {
          | Some(arr) => Belt.Array.get(arr, 0)->Belt.Option.flatMap(Js.Json.decodeString)
          | None => None
          }
        }
        switch s {
        | Some(s) => Js.Dict.set(out, k, s)
        | None => ()
        }
      })
      Ok(out)
    }
  }

// Go's []byte encodes as a base64 string, or "" for empty — treat missing as "".
let getStrOrEmpty = (dict, key) =>
  switch Js.Dict.get(dict, key) {
  | None => Ok("")
  | Some(v) =>
    switch Js.Json.decodeString(v) {
    | Some(s) => Ok(s)
    | None => Ok("") // null or non-string (e.g. empty byte slice edge case)
    }
  }

// Pretty-print JSON with 2-space indent for human-readable display.
@val external jsonStringifyPretty: (Js.Json.t, @as(json`null`) _, int) => string = "JSON.stringify"

// response_body is json.RawMessage — pretty-print it so the UI shows
// formatted JSON rather than a single-line blob.
let getJsonField = (dict, key) =>
  switch Js.Dict.get(dict, key) {
  | None => Ok("")
  | Some(v) => Ok(jsonStringifyPretty(v, 2))
  }

// API uses snake_case field names throughout.
let decodeChannel = (json): result<Types.channel, string> =>
  switch Js.Json.decodeObject(json) {
  | None => Error("expected channel object")
  | Some(d) =>
    switch (getStr(d, "slug"), getStr(d, "created_at")) {
    | (Ok(slug), Ok(createdAt)) => Ok({slug, createdAt})
    | (Error(e), _) | (_, Error(e)) => Error(e)
    }
  }

let decodeRequest = (json): result<Types.request, string> =>
  switch Js.Json.decodeObject(json) {
  | None => Error("expected request object")
  | Some(d) =>
    switch (
      getStr(d, "id"),
      getStr(d, "method"),
      getStr(d, "path"),
      getStrDict(d, "headers"),
      getStrDict(d, "query"),
      getStrOrEmpty(d, "body"),
      getStr(d, "received_at"),
      getInt(d, "response_status"),
      getJsonField(d, "response_body"),
    ) {
    | (
        Ok(id),
        Ok(method),
        Ok(path),
        Ok(headers),
        Ok(query),
        Ok(body),
        Ok(receivedAt),
        Ok(responseStatus),
        Ok(responseBody),
      ) =>
      Ok({id, method, path, headers, query, body, receivedAt, responseStatus, responseBody})
    | (Error(e), _, _, _, _, _, _, _, _)
    | (_, Error(e), _, _, _, _, _, _, _)
    | (_, _, Error(e), _, _, _, _, _, _)
    | (_, _, _, Error(e), _, _, _, _, _)
    | (_, _, _, _, Error(e), _, _, _, _)
    | (_, _, _, _, _, Error(e), _, _, _)
    | (_, _, _, _, _, _, Error(e), _, _)
    | (_, _, _, _, _, _, _, Error(e), _)
    | (_, _, _, _, _, _, _, _, Error(e)) =>
      Error(e)
    }
  }

// Decode an array of items using a decoder function; propagates first error.
let decodeArray = (items, decoder) =>
  Belt.Array.reduce(items, Ok([]), (acc, item) =>
    switch acc {
    | Error(e) => Error(e)
    | Ok(arr) =>
      switch decoder(item) {
      | Error(e) => Error(e)
      | Ok(v) => Belt.Array.concat(arr, [v])->Ok
      }
    }
  )

// Safe JSON parse of a response; returns Error on network/parse failure.
let responseJson = async (res: response) => {
  try {
    let j = await json(res)
    Ok(j)
  } catch {
  | Js.Exn.Error(e) => Error(Js.Exn.message(e)->Belt.Option.getWithDefault("parse error"))
  }
}

// ── Public API ───────────────────────────────────────────────────────────────

// API returns bare arrays, not wrapped objects.
let fetchChannels: unit => promise<result<array<Types.channel>, string>> = async () => {
  try {
    let res = await fetch("/_/api/channels")
    switch await responseJson(res) {
    | Error(e) => Error(e)
    | Ok(json) =>
      switch Js.Json.decodeArray(json) {
      | None => Error("expected array of channels")
      | Some(items) => decodeArray(items, decodeChannel)
      }
    }
  } catch {
  | Js.Exn.Error(e) => Error(Js.Exn.message(e)->Belt.Option.getWithDefault("network error"))
  }
}

let fetchRequests: string => promise<result<array<Types.request>, string>> = async slug => {
  try {
    let res = await fetch(`/_/api/channels/${slug}/requests`)
    switch await responseJson(res) {
    | Error(e) => Error(e)
    | Ok(json) =>
      switch Js.Json.decodeArray(json) {
      | None => Error("expected array of requests")
      | Some(items) => decodeArray(items, decodeRequest)
      }
    }
  } catch {
  | Js.Exn.Error(e) => Error(Js.Exn.message(e)->Belt.Option.getWithDefault("network error"))
  }
}

let createChannel: string => promise<result<Types.channel, string>> = async slug => {
  try {
    let slugEncoded = Js.Json.stringifyAny(slug)->Belt.Option.getWithDefault(`"${slug}"`)
    let body = `{"slug":${slugEncoded}}`
    let init = makeInit({
      "method": "POST",
      "headers": {"Content-Type": "application/json"},
      "body": body,
    })
    let res = await fetchWithInit("/_/api/channels", init)
    switch await responseJson(res) {
    | Error(e) => Error(e)
    | Ok(json) => decodeChannel(json) // API returns the channel object directly
    }
  } catch {
  | Js.Exn.Error(e) => Error(Js.Exn.message(e)->Belt.Option.getWithDefault("network error"))
  }
}

let clearRequests: string => promise<result<unit, string>> = async slug => {
  try {
    let init = makeInit({"method": "DELETE"})
    let res = await fetchWithInit(`/_/api/channels/${slug}/requests`, init)
    if ok(res) {
      Ok()
    } else {
      Error("clear requests failed: non-2xx response")
    }
  } catch {
  | Js.Exn.Error(e) => Error(Js.Exn.message(e)->Belt.Option.getWithDefault("network error"))
  }
}

// args: channelSlug, requestId, responseStatus, responseBody
let patchRequest: (string, string, int, string) => promise<result<Types.request, string>> = async (
  channelSlug,
  requestId,
  responseStatus,
  responseBody,
) => {
  try {
    // Stringify responseBody so that embedded quotes/newlines are safely escaped.
    // responseBody is already valid JSON text from the textarea (validated in EditResponseModal).
    // Embed it directly — do NOT re-stringify, which would wrap it in quotes and escape it.
    // Empty body defaults to {} (the server requires a valid JSON value).
    let responseBodyJson = Js.String2.trim(responseBody) === "" ? "{}" : responseBody
    let body = `{"response_status":${string_of_int(
        responseStatus,
      )},"response_body":${responseBodyJson}}`
    let init = makeInit({
      "method": "PATCH",
      "headers": {"Content-Type": "application/json"},
      "body": body,
    })
    let res = await fetchWithInit(`/_/api/channels/${channelSlug}/requests/${requestId}`, init)
    switch await responseJson(res) {
    | Error(e) => Error(e)
    | Ok(json) => decodeRequest(json)
    }
  } catch {
  | Js.Exn.Error(e) => Error(Js.Exn.message(e)->Belt.Option.getWithDefault("network error"))
  }
}
