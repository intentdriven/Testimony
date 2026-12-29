import {api, button, closeModal, control, el, icon, modal} from './ui.js';

export async function showExport(path, name, {merged, links}, task) {
  const {signal} = task;
  const dlg = modal('Export session');
  const report = control('a', 'download-report', 'Download report only', 'btn');
  report.href = links.report;
  report.download = '';
  report.append(icon('download'), 'Download report');
  let checking = false;
  report.onclick = event => {
    event.preventDefault();
    download(report, report.href, report.download);
  };
  const status = el('p', 'small', 'Checking session files…');
  status.setAttribute('role', 'status');
  const complete = el('section', 'export-choice', el('h3', '', 'Complete session · ZIP'), status);
  dlg.append(el('strong', 'export-name', name),
    el('section', 'export-choice', el('h3', '', 'Report only · Markdown'),
      el('p', 'small', merged ?
        'A readable timeline and findings. Links to the transcript and recordings work when those files are beside the report.' :
        'Session details and recording links. No timeline is available yet. Keep the recordings beside the report to use the links.'),
      report), complete);
  dlg.showModal();
  const leave = () => { if (dlg.open && !dlg.inert) closeModal(dlg); };
  signal.addEventListener('abort', leave, {once: true});
  dlg.addEventListener('close', () => task.abort(), {once: true});

  const error = el('p', 'form-error');
  error.setAttribute('role', 'alert');
  async function download(control, url, filename) {
    if (checking) return;
    checking = true;
    control.after(error);
    error.textContent = '';
    control.setAttribute('aria-disabled', 'true');
    if (control instanceof HTMLButtonElement) control.disabled = true;
    try {
      // GET checks the same choice again in case the session changes
      // between this preflight and the browser's download.
      const response = await fetch(url, {method: 'HEAD', signal});
      if (!dlg.open || dlg.inert) return;
      if (!response.ok) {
        error.textContent = response.status === 409 ? 'The session changed or is busy. Refresh the library and reopen Export.' :
          'Could not prepare the download. Check the session files and try again.';
        return;
      }
      const link = el('a');
      link.download = filename;
      link.href = url;
      link.click();
      closeModal(dlg);
    } catch {
      error.textContent = 'Could not reach Testimony. Check that the command is still running.';
    } finally {
      checking = false;
      control.removeAttribute('aria-disabled');
      if (control instanceof HTMLButtonElement) control.disabled = false;
      if (error.textContent && dlg.open && !dlg.inert) {
        control.focus({preventScroll: true});
        error.scrollIntoView({block: 'nearest'});
      }
    }
  }

  // The standalone report remains available even when a raw file cannot
  // be opened. No download starts until the operator chooses a format.
  try {
    const info = await api(path + '/export', {signal});
    if (!dlg.open || dlg.inert) return;
    report.download = info.reportName;
    report.title = info.reportName;
    const files = el('ul', 'export-files');
    for (const file of info.files) files.append(el('li', '', el('code', '', file)));
    const url = info.archiveURL;
    const archive = button('download-archive', 'Download complete session as ZIP', 'btn primary',
      () => download(archive, url, info.archiveName), icon('download'), 'Download ZIP');
    archive.title = info.archiveName;
    status.textContent = info.files.length + ' files, including the report. Extract them together to use the links.';
    complete.append(files, el('div', 'privacy-warning row', icon('lock', 17),
      'Raw captures and recordings can contain private information. Check the files before sharing.'), archive);
  } catch (e) {
    status.classList.add('warn');
    status.textContent = e.message;
  }
}
