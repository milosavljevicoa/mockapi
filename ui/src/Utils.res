// Format ISO timestamp to local human-readable time string.
// Uses Js.Date to parse, then toLocaleTimeString for locale-aware formatting.
// Falls back to the raw string if the date parses to NaN (invalid ISO input).
let fmtTimestamp = (iso: string): string => {
  let d = Js.Date.fromString(iso)
  // getTime returns NaN for invalid dates; NaN !== NaN is the JS idiom to detect it.
  if Js.Date.getTime(d) !== Js.Date.getTime(d) {
    iso
  } else {
    Js.Date.toLocaleTimeString(d)
  }
}

// Format byte count to a human-readable string.
let fmtSize = (bytes: int): string => {
  let b = float_of_int(bytes)
  if b < 1024.0 {
    `${string_of_int(bytes)} B`
  } else if b < 1024.0 *. 1024.0 {
    let kb = b /. 1024.0
    // One decimal place, trim trailing zero manually for clean display.
    let s = Js.Float.toFixedWithPrecision(kb, ~digits=1)
    `${s} KB`
  } else {
    let mb = b /. (1024.0 *. 1024.0)
    let s = Js.Float.toFixedWithPrecision(mb, ~digits=1)
    `${s} MB`
  }
}

// Strip the channel slug prefix from a request path.
// e.g. stripSlugPrefix("my-channel", "/my-channel/users") => "/users"
// If the path does not start with "/<slug>", return it unchanged.
let stripSlugPrefix = (slug: string, path: string): string => {
  let prefix = `/${slug}`
  if Js.String2.startsWith(path, prefix) {
    Js.String2.sliceToEnd(path, ~from=Js.String2.length(prefix))
  } else {
    path
  }
}

// Escape HTML special characters to prevent XSS when injecting into innerHTML.
let escHtml = (s: string): string => {
  s
  ->Js.String2.replaceByRe(%re("/&/g"), "&amp;")
  ->Js.String2.replaceByRe(%re("/</g"), "&lt;")
  ->Js.String2.replaceByRe(%re("/>/g"), "&gt;")
  ->Js.String2.replaceByRe(%re("/\"/g"), "&quot;")
  ->Js.String2.replaceByRe(%re("/'/g"), "&#39;")
}

// Recursive JSON pretty-printer that wraps values in syntax-highlight spans.
// indent tracks the current depth (2 spaces per level).
// ALL text content is passed through escHtml before HTML emission.
let rec highlightValue = (json: Js.Json.t, indent: int): string => {
  let pad = Js.String2.repeat("  ", indent)
  let padInner = Js.String2.repeat("  ", indent + 1)

  switch Js.Json.classify(json) {
  | JSONString(s) =>
    `<span class="json-string">"${escHtml(s)}"</span>`

  | JSONNumber(n) =>
    // Use Js.Float.toString for clean representation (avoids trailing .0 for integers
    // since JS numbers like 42.0 stringify as "42").
    `<span class="json-number">${escHtml(Js.Float.toString(n))}</span>`

  | JSONTrue =>
    `<span class="json-bool">true</span>`

  | JSONFalse =>
    `<span class="json-bool">false</span>`

  | JSONNull =>
    `<span class="json-null">null</span>`

  | JSONArray(items) =>
    if Belt.Array.length(items) === 0 {
      "[]"
    } else {
      let inner =
        items
        ->Belt.Array.map(item => `${padInner}${highlightValue(item, indent + 1)}`)
        ->Js.Array2.joinWith(",\n")
      `[\n${inner}\n${pad}]`
    }

  | JSONObject(dict) =>
    let keys = Js.Dict.keys(dict)
    if Belt.Array.length(keys) === 0 {
      "{}"
    } else {
      let inner =
        keys
        ->Belt.Array.map(key => {
          // Both key name and string values go through escHtml.
          let keyHtml = `<span class="json-key">"${escHtml(key)}"</span>`
          let valHtml = switch Js.Dict.get(dict, key) {
          | Some(v) => highlightValue(v, indent + 1)
          | None => "" // structurally impossible — keys came from the same dict
          }
          `${padInner}${keyHtml}: ${valHtml}`
        })
        ->Js.Array2.joinWith(",\n")
      `{\n${inner}\n${pad}}`
    }
  }
}

// Parse a JSON string and return syntax-highlighted HTML.
// Falls back to escHtml(raw) if the string is not valid JSON.
let highlightJson = (raw: string): string => {
  switch Js.Json.parseExn(raw) {
  | json => highlightValue(json, 0)
  | exception _ => escHtml(raw)
  }
}

// Decode a base64-encoded string to UTF-8.
// atob gives a Latin-1 byte string; TextDecoder converts it to proper UTF-8.
// Returns the original string on any error (bad base64, missing browser API, etc.).
@val external atob: string => string = "atob"
@send external textDecoderDecode: ({..}, {..}) => string = "decode"
@val external uint8ArrayFromArray: array<int> => {..} = "Uint8Array.from"

let decodeBody = (encoded: string): string => {
  try {
    // atob decodes base64 to a byte string (each char = one byte 0–255).
    let byteStr = atob(encoded)
    let len = Js.String2.length(byteStr)
    // Build a Uint8Array of char codes to feed to TextDecoder so that
    // multi-byte UTF-8 sequences (e.g. emoji, non-ASCII) round-trip correctly.
    let bytes = Belt.Array.makeBy(len, i => Js.String2.charCodeAt(byteStr, i)->int_of_float)
    let uint8 = uint8ArrayFromArray(bytes)
    let decoder = %raw(`new TextDecoder("utf-8")`)
    textDecoderDecode(decoder, uint8)
  } catch {
  | _ => encoded
  }
}

// Map HTTP method to a full literal Tailwind badge class string.
// Full literal strings per branch — Tailwind v4's static scanner cannot
// detect class names that are built by string concatenation at runtime.
let methodColorClass = (method: string): string => {
  switch method {
  | "GET" => "bg-green-600 text-white"
  | "POST" => "bg-blue-600 text-white"
  | "PUT" => "bg-yellow-600 text-white"
  | "PATCH" => "bg-orange-500 text-white"
  | "DELETE" => "bg-red-600 text-white"
  | "HEAD" => "bg-purple-600 text-white"
  | "OPTIONS" => "bg-gray-500 text-white"
  | _ => "bg-gray-600 text-white"
  }
}
