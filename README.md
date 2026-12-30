<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/testimony-dark.png">
    <img src=".github/assets/testimony.png" width="116" height="116" alt="Testimony logo: five upright bars, three of them with sliders">
  </picture>
  <h1>Testimony</h1>
  <!-- web:tagline -->
  <p><strong>Listen to what your users said. See what they clicked.</strong></p>
  <!-- /web:tagline -->
  <p>
  <a href="https://github.com/intentdriven/Testimony/releases/latest"><img src="https://img.shields.io/github/v/release/intentdriven/Testimony" alt="Latest release"></a>
  <a href="https://github.com/intentdriven/Testimony/actions/workflows/ci.yml"><img src="https://github.com/intentdriven/Testimony/actions/workflows/ci.yml/badge.svg" alt="Build"></a>
  <a href="https://github.com/intentdriven/Testimony/commits/main"><img src="https://img.shields.io/github/last-commit/intentdriven/Testimony?cacheSeconds=300" alt="Last commit"></a>
  <br>
  <a href="#install"><img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.22+"></a>
  <a href="https://github.com/intentdriven/abcd"><img src="https://img.shields.io/badge/managed%20with-abcd-blue" alt="Managed with abcd"></a>
  <a href="#install"><img src="https://img.shields.io/badge/macOS-000000?logo=apple&amp;logoColor=white" alt="macOS"></a>
  <a href="https://github.com/intentdriven/Testimony/actions/workflows/ci.yml"><img src="https://img.shields.io/badge/Linux-core%20CI--tested-FCC624?logo=linux&amp;logoColor=black" alt="Linux core CI-tested"></a>
  <br>
  <a href="https://github.com/intentdriven/Testimony/releases/latest"><img src="https://img.shields.io/badge/status-experimental-orange?style=for-the-badge" alt="Experimental"></a>
  </p>
  <p><a href="#example">Watch the demo</a> · <a href="#install">Install</a> · <a href="#tutorial">First session</a> · <a href="docs/how-to/use-the-local-interface.md">Browser guide</a> · <a href="docs/reference/cli.md">Commands</a> · <a href="docs/explanation/privacy.md">Privacy</a></p>
</div>

<!-- web:intro -->

Testimony records people thinking aloud while they use your software, and
lines up what they said with what they clicked. Select a sentence to see the
clicks and terminal output around it, replay the recording, or share a report
with your team. Recordings, transcripts and speech recognition stay on your
computer, in open files that other tools can read.

<!-- /web:intro -->

## Example

![Session replay](.github/assets/session.gif)

## Install

Open **Terminal**, paste this command, and press **Enter** (or **Return** on a Mac).

<!-- web:install -->

```sh
curl -fsSL https://raw.githubusercontent.com/intentdriven/Testimony/main/install.sh | sh
```

<!-- /web:install -->

If the installer shows a line starting with `export PATH=`, copy the whole
line into Terminal and press **Enter**. You can skip the optional tools
for this tutorial.

## Tutorial

Try an offline session with a synthetic voice and a screen recording.
You don’t need a microphone.

### 1. Open Testimony

In Terminal, type the following command and press **Enter**.

<!-- web:open -->

```sh
testimony open
```

<!-- /web:open -->

**Testimony opens in your web browser.** Leave the Terminal window open
while you work. The browser connects to Testimony on your computer.

If the page doesn’t open, copy the full link starting with `http://` from
Terminal, paste it into your browser’s address bar, and press **Enter**.
Keep the link private. It opens your library while Testimony is running.

### 2. Open the sample

On the welcome screen, click **Explore a sample session**.

<img src=".github/assets/welcome.png" width="720" alt="The welcome screen with Explore a sample session highlighted beside the recording and import buttons">

The **Timeline** shows what the participant said and did. **Findings**
lists the moments to review.

<details>
<summary>Already have sessions in your library?</summary>

In the Terminal window running Testimony, press **Ctrl+C** to stop it.
Run `testimony sample`, then copy and run the `open -out` command it
prints. In the browser, enter the `sample-` folder name shown after
“search for” in **Search sessions**. Open **Testimony demo**.

</details>

### 3. Replay a moment

Under **Findings**, click the first **Bug**. Testimony highlights the
sentence at `00:22`. Under **Nearby actions**, you can see the participant
click **Save** a second time at `00:24`.

<img src=".github/assets/moment.png" width="720" alt="The selected sentence between two Save clicks, with Replay clip highlighted next to Nearby actions">

Click **Replay clip** to hear the participant and see the screen as they
saw it. Watch the button after the click. Can you tell whether the change
was saved?

### 4. Save the report

Close the clip with the **×** in the top-right corner. Click **Export**,
then **Download report**. Your browser saves a Markdown file you can
read in any text editor.

Use **Download ZIP** if you also want the transcript, recordings, and any
raw captures. Check the file list before sharing.

### 5. Finish

Close the browser tab. Return to the Terminal window where you ran
`testimony open` and press **Ctrl+C** to stop Testimony. Your sample
stays in the library for next time.
