// Live online sessions (/admin/radius/sessions). Every 10 s, while the page is visible and not paused, it fetches
// the same URL as JSON. Alpine shows the tiles. Rows are matched by data-id and updated in place, so
// the checkboxes and the focus stay put. New rows flash once; rows that ended fade out.
(function () {
  var EVERY_MS = 10000, NEW_MS = 1600, ENDED_MS = 600;

  function setText(li, field, text) {
    var el = li.querySelector('[data-f="' + field + '"]');
    if (el && el.textContent !== text) el.textContent = text;
  }

  function flash(el, cls, ms) {
    el.classList.add(cls);
    setTimeout(function () { el.classList.remove(cls); }, ms);
  }

  // the Disconnect selected button shows only while a session is ticked
  function syncBulk() {
    var btn = document.querySelector('[data-bulk-disconnect]');
    if (btn) btn.classList.toggle('hidden', !document.querySelector('input[name=ids]:checked'));
  }
  // while a session is ticked the refresh waits, so the rows and the selection stay as the user left them
  function selecting() {
    return !!document.querySelector('input[name=ids]:checked');
  }
  // ended rows fade out and go, except the ones the user has ticked
  function sweepEnded() {
    document.querySelectorAll('#sess-body .row-ended').forEach(function (li) {
      if (!li.querySelector('input:checked')) li.remove();
    });
  }
  document.addEventListener('change', function () { syncBulk(); sweepEnded(); });

  function fill(li, r, labels) {
    ['user', 'plan', 'nas', 'ip', 'mac', 'for', 'up', 'down', 'rate', 'limit'].forEach(function (f) {
      setText(li, f, r[f] == null ? '' : String(r[f]));
    });
    var dur = li.querySelector('[data-f="for"]');
    if (dur) dur.title = r.start || '';
    var body = li.querySelector('[data-f="body"]');
    if (body) body.classList.toggle('opacity-[0.55]', !!r.stale);
    var dot = li.querySelector('[data-f="dot"]');
    if (dot) dot.className = 'size-2 shrink-0 rounded-full ' + (r.stale ? 'bg-warn-fg' : 'bg-ok-fg');
    var stale = li.querySelector('[data-f="stale"]');
    if (stale) stale.classList.toggle('hidden', !r.stale);
    var multi = li.querySelector('[data-f="multi"]');
    if (multi) {
      multi.textContent = (labels.sessions || '%d').replace('%d', r.multi);
      multi.classList.toggle('hidden', !(r.multi > 1));
    }
    var limitBox = li.querySelector('[data-f="limit-box"]');
    if (limitBox) limitBox.classList.toggle('hidden', !r.limit);
    var bar = li.querySelector('[data-f="bar"]');
    if (bar) {
      bar.style.width = (r.pct || 0) + '%';
      bar.className = 'block h-full rounded-full ' + (r.at_limit ? 'bg-warn-fg' : 'bg-ok-fg');
    }
    var barBox = li.querySelector('[data-f="bar-box"]');
    if (barBox) barBox.setAttribute('aria-label', labels.speed + ': ' + r.rate + ' / ' + r.limit);
    var box = li.querySelector('input[name=ids]');
    if (box) box.setAttribute('aria-label', r.user);
    var form = li.querySelector('form');
    if (form) form.dataset.confirm = labels.disconnect + ' ' + r.user + '?';
    var off = li.querySelector('form button');
    if (off) off.setAttribute('aria-label', labels.disconnect + ' ' + r.user);
  }

  window.liveSessions = function () {
    return {
      tiles: {},
      status: '',
      failed: false,
      paused: false,
      labels: {},
      body: null,
      tpl: null,
      url: '',

      init: function () {
        var el = this.$el, st = {};
        try { st = JSON.parse(el.dataset.state || '{}'); } catch (e) { st = {}; }
        this.tiles = st.tiles || {};
        this.labels = {
          disconnect: el.dataset.disconnect || '',
          updated: el.dataset.updated || '',
          failed: el.dataset.failed || '',
          empty: el.dataset.empty || '',
          idle: el.dataset.idle || '',
          pause: el.dataset.pause || '',
          resume: el.dataset.resume || '',
          paused: el.dataset.paused || '',
          speed: el.dataset.speed || '',
          sessions: el.dataset.sessions || ''
        };
        this.status = this.labels.idle;
        this.body = document.getElementById('sess-body');
        this.tpl = document.getElementById('sess-row-tpl');
        this.url = el.dataset.url + window.location.search;
        var self = this;
        setInterval(function () { if (self.live()) self.refresh(); }, EVERY_MS);
        document.addEventListener('visibilitychange', function () { if (self.live()) self.refresh(); });
      },

      // polling runs unless the page is hidden, paused, or the user has ticked a session
      live: function () {
        return !document.hidden && !this.paused && !selecting();
      },

      togglePause: function () {
        this.paused = !this.paused;
        if (this.paused) { this.status = this.labels.paused; return; }
        this.status = this.labels.idle;
        this.refresh();
      },

      refresh: function () {
        var self = this;
        return fetch(this.url, { credentials: 'same-origin', cache: 'no-store', headers: { Accept: 'application/json' } })
          .then(function (res) {
            if (!res.ok) throw new Error('HTTP ' + res.status);
            return res.json();
          })
          .then(function (v) {
            self.tiles = v.tiles || {};
            self.rows(v.rows || []);
            self.failed = false;
            self.status = self.labels.updated.replace('%s', new Date().toLocaleTimeString());
          })
          .catch(function () { self.failed = true; self.status = self.labels.failed; });
      },

      rows: function (list) {
        var body = this.body, self = this, ids = {}, prev = null;
        var empty = body.querySelector('.sess-empty');
        if (empty && list.length) empty.remove();
        list.forEach(function (r) {
          ids[r.id] = true;
          var li = body.querySelector('[data-id="' + r.id + '"]');
          if (!li) {
            li = self.tpl.content.firstElementChild.cloneNode(true);
            li.setAttribute('data-id', r.id);
            flash(li, 'row-new', NEW_MS);
          }
          li.classList.remove('row-ended');
          fill(li, r, self.labels);
          var want = prev ? prev.nextElementSibling : body.firstElementChild;
          if (li !== want) body.insertBefore(li, want);
          prev = li;
        });
        // sessions that are no longer open: fade out, then remove
        body.querySelectorAll('[data-id]').forEach(function (li) {
          if (ids[li.getAttribute('data-id')] || li.classList.contains('row-ended')) return;
          li.classList.add('row-ended');
        });
        setTimeout(sweepEnded, ENDED_MS);
        syncBulk();
        if (!list.length && !body.querySelector('[data-id]')) {
          var none = document.createElement('li');
          none.className = 'sess-empty py-8 text-center text-ink-2';
          none.textContent = this.labels.empty;
          body.appendChild(none);
        }
      }
    };
  };
})();
