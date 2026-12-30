# Instrument your own app

Send clicks and field changes from a local web app to Testimony. A small
script in the page records which controls the participant uses. You can
then match those actions with speech in the report.

Run the browser, your development server and Testimony on the same
computer. Use a test account and synthetic data. Agree with the participant
what you record before starting. The example below records identifiers
and event types. It leaves out typed values and page contents.

## 1. Start the capture server

Run `testimony --help` first. Use the command below only if the list
includes `record clicks`. **On v0.4.0 use `testimony demo` instead.**
That release can start the microphone even with `record clicks --help`.

```sh
testimony record clicks
```

Note the session directory and leave the terminal open. The capture
server listens on the local computer on port 8737. To use another port,
add `-addr :8738` to the same command and update the proxy in step 5.
Open your own app for the session. The page at the capture server’s root
is the built-in demo.

Clicks-only capture uses the app name “testimony demo” and the task
“Explore the settings prototype and think aloud”. These labels appear in
the report and analysis request. To set your own labels, use the following
command **instead**. On macOS it also starts the microphone and requires
ffmpeg. Only use it if you intend to record audio. On Linux it saves the
labels and serves the capture endpoints without recording audio or video.

```sh
testimony record -demo -app "Settings" -participant P1 -task "Change the display name"
```

## 2. Add stable `data-testid` attributes

Give the controls you want to track a short, unique name that stays the
same when the layout changes. Keep names independent of participant data.

```html
<button data-testid="save-btn">Save</button>
```

The selector `[data-testid=save-btn]` identifies this button in the
report. You can also [map a finding to the source](map-findings-to-code.md)
by searching for `save-btn`.

## 3. Post normalised interactions

Add the following script to your local test page. Load it once. It looks
for the closest labelled control, so a click on an icon inside the button
also counts. It ignores events created by application code, such as a
script calling `button.click()`.

```html
<script>
(function () {
  function post(url, body, keepalive) {
    var json = JSON.stringify(body);
    fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: json,
      keepalive: keepalive
    }).then(function (response) {
      if (response.status !== 204) {
        console.warn("Testimony capture returned", response.status);
      }
    }).catch(function () {
      console.warn("Check the Testimony server and proxy.");
    });
  }

  function capture(event) {
    if (!event.isTrusted || !(event.target instanceof Element)) return;
    var control = event.target.closest("[data-testid]");
    if (!control) return;
    post("/api/interactions", {
      t: Date.now(),
      kind: event.type === "click" ? "click" : "input",
      selector: "[data-testid=" + control.getAttribute("data-testid") + "]"
    }, true);
  }

  document.addEventListener("click", capture, true);
  document.addEventListener("change", capture, true);
})();
</script>
```

Each request contains one JSON object. The two required fields are `t`,
a positive integer counting milliseconds since the Unix epoch, and `kind`,
a string naming the action. `Date.now()` uses the same clock as the local
capture server.

For more detail you can include `text` for a short label, `route` for a
page such as `#general`, or `value` for a field’s new value. Each is a
string. Only include fields you intend to share. Even fields the report
ignores can remain in the saved interaction file. Reserve `terminal_output`
for [imported terminal recordings](record-a-terminal-session.md).

## 4. Optionally post raw rrweb batches

Skip this step if you only need the timeline and report. The optional
[rrweb](https://github.com/rrweb-io/rrweb) archive can include page
contents, form data and pointer movements. A complete session ZIP can
include the archive. Review [Privacy](../explanation/privacy.md) before
enabling it.

To use the same library as the demo, put this tag before the script in
step 3. The browser contacts an external server for the library and checks
the downloaded file against the integrity value. If the file is unavailable
or the check fails, the script in step 3 still captures interactions.

```html
<script src="https://cdn.jsdelivr.net/npm/rrweb@1.1.3/dist/rrweb.min.js" integrity="sha384-lIPruYh4QgKHQNsZLWK/05lMi/1akHFm+3AWXsHS7s1RuNc+xq16cGby8i1FiV4h" crossorigin="anonymous"></script>
```

Insert this code inside the script in step 3, immediately before
`})();`, so it can call `post`.

```js
  if (window.rrweb) {
    var buf = [];
    function flush(finalBatch) {
      if (buf.length) post("/api/events", buf.splice(0, buf.length), finalBatch);
    }
    rrweb.record({ emit: function (event) { buf.push(event); } });
    setInterval(function () { flush(false); }, 2000);
    window.addEventListener("pagehide", function () { flush(true); });
  }
```

The browser can refuse a large request or drop a final batch as the page
closes. Check that your page’s snapshots fit and arrive during a trial
run. Testimony keeps raw events for reference. They do not become timeline
entries or a playable screen recording.

## 5. Reach the endpoints from your app’s origin

Configure your local development server to forward the two paths to
Testimony. This lets the browser post to the same address that serves your
app. Keep the proxy local and check for conflicts with your app’s own
routes. For example, in a Vite project the configuration looks like this.

```js
// vite.config.js
export default {
  server: {
    proxy: {
      "/api/interactions": "http://localhost:8737",
      "/api/events": "http://localhost:8737",
    },
  },
};
```

Restart the development server and open your app using `localhost`. If
the proxy cannot connect, check the port and use the IPv4 loopback
address for the proxy target. Both endpoints require local connections,
a local `Host` and a local `Origin` when present.

| Endpoint | POST body | Saved file |
|---|---|---|
| `/api/interactions` | One interaction object | `interactions.jsonl` |
| `/api/events` | An array of raw events | `events.rrweb.jsonl` |

## 6. Check capture before recording the session

Click **Save**. In the browser’s network panel, look for a POST to
`/api/interactions` with status `204`. Check the capture terminal and
browser console for errors.

| Status | What to check |
|---|---|
| `400` | Send valid JSON in the expected shape. Check the timestamp and event kind. |
| `403` | Keep the browser and both servers on the same computer. Use a loopback address. |
| `404` or `405` | Check the exact path, including any trailing slash, and use POST. |
| `413` | Reduce the record or batch size. If the session is full, start a new session. |
| `415` | Send `Content-Type: application/json`. |
| `500` | Check the capture terminal for a file write error. |

An interaction body is limited to 4 MiB and a raw batch to 8 MiB. Each
saved line, including the entry that wraps an interaction in the timeline,
must fit within 4 MiB. The interactions file and merged timeline each have
a 16 MiB limit. See the [capture reference](../reference/cli.md#testimony-record-clicks).

## 7. Build the report

Close the test page and stop the trial with Ctrl+C. Start a fresh session
using the same capture command and reopen the app. This keeps the trial
click out of the evidence. When the participant finishes, wait for
pending requests, stop any external recorder and press Ctrl+C in the
capture terminal.

Set `session` to the directory printed for the participant’s session.

```sh
session="$HOME/Testimony/sessions/2026-07-17_174858"
```

For microphone audio from `record -demo`, run
`testimony transcribe -session "$session"`. For a separate recording,
[pass the file with `-audio`](transcribe-a-recording.md#transcribe-an-external-recording).
Skip transcription for clicks alone.

```sh
testimony merge -session "$session"
testimony report -session "$session"
```

Open `report.md` in the session directory and look for the selectors
beside the participant’s words or as standalone actions.
