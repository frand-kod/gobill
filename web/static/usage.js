// Customer dashboard scripts. Loaded without defer, so window.gbCountdown and window.portalLive exist before
// Alpine (deferred) starts. The live card polls /portal/usage.json every 15 s while the tab is visible; it
// shows the same speed meter as the admin online sessions page (sessions.js).
(function () {
  var EVERY_MS = 15000;

  // gbCountdown: the plan's time left, ticking once a second. Same wording as Go's pWords.countdown.
  window.gbCountdown = function (end, now, w) {
    var t0 = Date.now() / 1000;
    return {
      tick: 0,
      init: function () { var self = this; setInterval(function () { self.tick++; }, 1000); },
      get left() {
        this.tick;
        var s = Math.floor(end - (now + Date.now() / 1000 - t0));
        if (s <= 0) return w.done;
        var d = Math.floor(s / 86400), h = Math.floor(s % 86400 / 3600), m = Math.floor(s % 3600 / 60), t;
        if (d > 0) t = d + " " + w.days + (h > 0 ? " " + h + " " + w.hours : "");
        else if (h > 0) t = h + " " + w.hours + (m > 0 ? " " + m + " " + w.minutes : "");
        else t = (m === 0 ? 1 : m) + " " + w.minutes;
        return t + " " + w.left;
      }
    };
  };

  window.portalLive = function () {
    return {
      live: {},
      status: '',
      url: '',
      labels: {},

      init: function () {
        var el = this.$el, st = {};
        try { st = JSON.parse(el.dataset.state || '{}'); } catch (e) { st = {}; }
        this.live = st;
        this.url = el.dataset.url;
        this.status = el.dataset.idle || '';
        this.labels = { updated: el.dataset.updated || '', failed: el.dataset.failed || '' };
        var self = this;
        setInterval(function () { if (!document.hidden) self.refresh(); }, EVERY_MS);
        document.addEventListener('visibilitychange', function () { if (!document.hidden) self.refresh(); });
      },

      refresh: function () {
        var self = this;
        return fetch(this.url, { credentials: 'same-origin', cache: 'no-store', headers: { Accept: 'application/json' } })
          .then(function (res) {
            if (!res.ok) throw new Error('HTTP ' + res.status);
            return res.json();
          })
          .then(function (v) {
            self.live = v;
            self.status = self.labels.updated.replace('%s', new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' }));
          })
          .catch(function () { self.status = self.labels.failed; });
      },

      // gauge is the dash length of the speedometer arc (pathLength 100).
      gauge: function () {
        return (this.live.online ? this.live.pct || 0 : 0) + ' 100';
      },

      // seg is the class of meter segment i: lit in the tone's colour, or the line colour.
      seg: function (i) {
        return 'h-3 w-1.5 rounded-sm ' + ((this.live.bars || [])[i] || 'bg-line');
      }
    };
  };

  // gbUsageLine draws the customer's 30-day usage as a line chart on canvas[data-series] (radius_usage.html).
  // It is drawn when its tab first opens and resized each time after that. The colours are read once.
  window.gbUsageLine = function (el) {
    if (!el) return;
    if (el.gbChart) { el.gbChart.resize(); return; }
    if (!window.Chart) return;
    var css = getComputedStyle(document.documentElement);
    var text = css.getPropertyValue('--text-2').trim() || '#575f69';
    var grid = css.getPropertyValue('--border').trim() || '#cfd4db';
    var down = css.getPropertyValue('--info-fg').trim() || '#1a5a9e';
    var up = css.getPropertyValue('--warn-fg').trim() || '#7a4a00';
    var s = JSON.parse(el.dataset.series || '{}'), last = (s.labels || []).length - 1;
    var reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    // alpha adds a two-digit alpha to a #rrggbb colour; the gradient fades the download colour out
    function alpha(c, a) { return c.charAt(0) === '#' && c.length === 7 ? c + Math.round(a * 255).toString(16).padStart(2, '0') : c; }
    // bytes formats an axis tick the way Go's HumanBytes formats a total: "512 B", "1.20 GB"
    function bytes(n) {
      var units = ['B', 'KB', 'MB', 'GB', 'TB'], i = 0, f = n;
      while (f >= 1024 && i < 4) { f /= 1024; i++; }
      return i === 0 ? Math.round(f) + ' B' : f.toFixed(2) + ' ' + units[i];
    }
    // short turns YYYY-MM-DD into DD/MM for the axis
    function short(d) { return d.slice(8, 10) + '/' + d.slice(5, 7); }
    function line(color, fill) {
      return { borderColor: color, fill: fill, cubicInterpolationMode: 'monotone', pointRadius: 0, pointHitRadius: 8, borderWidth: 2 };
    }
    var download = line(down, true);
    download.label = el.dataset.labelDown;
    download.data = s.down;
    download.backgroundColor = function (c) {
      var area = c.chart.chartArea;
      if (!area) return alpha(down, 0.2);
      var g = c.chart.ctx.createLinearGradient(0, area.top, 0, area.bottom);
      g.addColorStop(0, alpha(down, 0.28));
      g.addColorStop(1, alpha(down, 0));
      return g;
    };
    var upload = line(up, false);
    upload.label = el.dataset.labelUp;
    upload.data = s.up;
    el.gbChart = new Chart(el, {
      type: 'line',
      data: { labels: s.labels, datasets: [download, upload] },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        animation: reduce ? false : {},
        interaction: { mode: 'index', intersect: false },
        plugins: {
          legend: { position: 'top', align: 'start', labels: { color: text, boxWidth: 10, boxHeight: 10 } },
          tooltip: {
            mode: 'index',
            intersect: false,
            callbacks: {
              label: function (c) { return c.dataset.label + ': ' + (c.datasetIndex === 0 ? s.downText : s.upText)[c.dataIndex]; }
            }
          }
        },
        scales: {
          x: {
            ticks: { color: text, autoSkip: false, maxRotation: 0, callback: function (v, i) { return i % 5 === 0 || i === last ? short(s.labels[i]) : ''; } },
            grid: { display: false }
          },
          y: { beginAtZero: true, ticks: { color: text, callback: function (v) { return bytes(v); } }, grid: { color: grid } }
        }
      }
    });
  };
})();
