import {api, button, checkEvidenceSize, clock, control, el, fileField, icon, notice, sizedSelect, select} from './ui.js';

const labels = {
  unverified: 'To review', confirmed: 'Confirmed', rejected: 'Rejected', duplicate: 'Duplicate',
};

function badge(f) {
  const label = labels[f.status] + (f.of ? ' · ' + f.of : '');
  const mark = {unverified: 'clock', confirmed: 'check', rejected: 'close', duplicate: 'copy'};
  return el('span', 'badge ' + f.status, icon(mark[f.status], 14), label);
}

export function findings(session, path, section, showEvidence, updateCount, changed) {
  let items = session.findings, revision = session.revision, expanded = '', saving = false;
  const list = el('div', 'finding-list');
  const counts = el('span', 'count');
  const filter = select('filter-findings', 'Filter findings', [['all', 'All'], ...Object.entries(labels)], render);
  const headline = el('div', 'section-head row', el('h2', '', 'Findings'), counts, el('span', 'spacer'), sizedSelect(filter));
  section.append(headline, list);

  function saved(data, decision) {
    items = data.findings;
    revision = data.revision;
    if (section.isConnected) {
      // A verdict is accepted only at the displayed revision. It changes
      // just one card. A new import or changed filter needs the full list.
      const open = decision && expanded === decision.id && list.querySelector('.open');
      if (open) {
        const current = items.find(item => item.id === decision.id);
        if (matches(current)) open.replaceWith(findingCard(current));
        else {
          open.remove();
          if (!list.childElementCount) render();
        }
      } else render();
    }
    changed();
  }

  async function decide(item, verdict) {
    if (saving) return;
    const focused = list.contains(document.activeElement);
    const index = Array.from(list.children).findIndex(node => node.classList.contains('open'));
    saving = true;
    list.inert = true;
    try {
      const data = await api(path + '/review', {
        method: 'POST', headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({revision, finding: item.id, verdict}),
      });
      saved(data, item);
      notice(item.id + ' · Decision saved');
    } catch (e) {
      notice(e.message, true);
    } finally {
      saving = false;
      list.inert = false;
      if (focused && list.isConnected && document.activeElement === document.body) {
        // The verdict may have removed this card from the filtered list.
        const visible = list.querySelectorAll('.finding-summary');
        const target = list.querySelector('.open .finding-summary') ||
          visible[Math.min(index, visible.length - 1)] || filter;
        target.focus({preventScroll: true});
        target.scrollIntoView({block: 'nearest'});
      }
    }
  }

  function actions(f) {
    const panel = el('div', 'review-tools');
    if (f.ui?.selector || f.ui?.route) {
      panel.append(el('code', 'anchor', [f.ui.route, f.ui.selector].filter(Boolean).join('  ')));
    }
    const confirm = button('confirm-' + f.id, 'Confirm', 'btn accept', () => decide(f, 'confirmed'), icon('check', 15), 'Confirm');
    const reject = button('reject-' + f.id, 'Reject', 'btn', () => decide(f, 'rejected'), icon('close', 15), 'Reject');
    confirm.disabled = f.status === 'confirmed';
    reject.disabled = f.status === 'rejected';
    panel.append(el('div', 'row verdicts', confirm, reject));
    if (items.length > 1) {
      let target;
      const group = el('div', 'row duplicates');
      group.hidden = true;
      const duplicate = button('duplicate-' + f.id, 'Mark as duplicate', 'text-btn', () => {
        if (!target) {
          const choices = items.filter(other => other.id !== f.id).map(other => [other.id, other.id + ' · ' + other.quote.slice(0, 45)]);
          const save = button('save-duplicate-' + f.id, 'Save duplicate', 'btn', () => decide(f, 'duplicate-of-' + target.value), 'Save');
          target = select('target-' + f.id, 'Duplicate of', [['', 'Select finding'], ...choices], v => { save.disabled = !v; });
          save.disabled = true;
          group.append(sizedSelect(target), save);
        }
        group.hidden = !group.hidden;
        duplicate.setAttribute('aria-expanded', String(!group.hidden));
        if (!group.hidden) target.focus();
      }, icon('copy', 14), 'Mark as duplicate');
      duplicate.setAttribute('aria-expanded', 'false');
      panel.append(duplicate, group);
    }
    return panel;
  }

  function empty() {
    const box = el('div', 'empty-findings', icon('finding', 24), el('h3', '', 'No findings yet'));
    if (!session.timeline.some(e => e.src === 'speech')) {
      box.append(el('p', 'small', 'Findings need a transcript on the timeline so you can check each quote.'));
      return box;
    }
    const request = control('a', 'analysis-request', 'Download analysis request', 'btn');
    request.download = 'analysis-request.md';
    request.href = session.links.analysis;
    request.append(icon('download', 15), 'Analysis request');
    const file = control('input', 'import-findings', 'Import findings JSON');
    file.type = 'file';
    file.accept = '.json,application/json';
    file.onchange = async () => {
      const answer = file.files[0];
      if (!answer) return;
      file.disabled = true;
      try {
        checkEvidenceSize(answer, 'The findings file');
        const data = await api(path + '/findings', {method: 'POST', body: answer});
        saved(data);
        notice('Findings ready for review.');
      } catch (e) {
        file.value = '';
        file.oninput();
        file.disabled = false;
        notice(e.message, true);
      }
    };
    box.append(el('p', 'small', 'Download the text request, run it with a local model, then import the JSON answer.'),
      request, fileField('Import findings', file, false));
    return box;
  }

  const matches = f => filter.value === 'all' || filter.value === f.status;

  function findingCard(f) {
    const open = f.id === expanded;
    const type = f.type || 'Finding', status = badge(f);
    const time = clock(f.t), severity = 'Severity ' + f.severity;
    const quote = f.quote ? '“' + f.quote + '”' : 'No quote';
    const head = el('span', 'finding-label row', el('span', 'type', type), status);
    const foot = el('span', 'finding-foot row', el('time', '', time), el('span', '', f.id), el('span', '', '· ' + severity),
      el('span', 'spacer'), icon('down', 16));
    const name = [type, status.textContent, quote, time, f.id, severity].join(' · ');
    const btn = button('finding-' + f.id, name, 'finding-summary', () => {
      const previous = list.querySelector('.open');
      if (previous) {
        previous.classList.remove('open');
        previous.querySelector('.finding-summary').setAttribute('aria-expanded', 'false');
        previous.querySelector('.review-tools').remove();
      }
      expanded = previous === card ? '' : f.id;
      if (expanded) {
        card.classList.add('open');
        btn.setAttribute('aria-expanded', 'true');
        card.append(actions(f));
      }
      btn.focus({preventScroll: true});
      card.scrollIntoView({block: 'nearest'});
      if (expanded) showEvidence(f);
    }, head, el('span', 'quote', quote), foot);
    btn.setAttribute('aria-expanded', String(open));
    const card = el('article', open ? 'finding open' : 'finding', btn, open && actions(f));
    return card;
  }

  function render() {
    list.replaceChildren();
    counts.textContent = items.length;
    updateCount(items.length);
    filter.hidden = !items.length;
    if (!items.length) {
      list.append(empty());
      return;
    }
    for (const f of items) {
      if (matches(f)) list.append(findingCard(f));
    }
    if (!list.childElementCount) list.append(el('p', 'none', 'No findings match this filter.'));
  }

  render();
}
