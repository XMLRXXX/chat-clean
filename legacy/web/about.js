(function () {
  var chip = document.getElementById('verChip');
  var cached = null;

  function esc(s) {
    return String(s == null ? '' : s).replace(/[&<>"]/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c];
    });
  }

  function row(k, v, mono) {
    return '<div style="display:flex;gap:12px;padding:4px 0">' +
      '<div style="width:76px;flex:none;color:#7d8ca2">' + k + '</div>' +
      '<div style="word-break:break-all;' + (mono ? 'font-family:ui-monospace,Consolas,monospace;font-size:12px' : '') + '">' +
      esc(v) + '</div></div>';
  }

  function button(label, target) {
    return '<button data-t="' + target + '" style="flex:1;padding:9px 10px;border-radius:9px;' +
      'border:1px solid #24334a;background:#0c1219;color:#dbe7f5;font:600 12.5px/1 inherit;' +
      'cursor:pointer">' + label + '</button>';
  }

  function show(data) {
    var mask = document.createElement('div');
    mask.style.cssText = 'position:fixed;inset:0;z-index:9999;background:rgba(3,6,11,.74);' +
      'display:flex;align-items:center;justify-content:center';

    var box = document.createElement('div');
    box.style.cssText = 'width:460px;max-width:90vw;background:#0f151f;border:1px solid #1d2736;' +
      'border-radius:16px;padding:22px 24px;color:#e7eef8;box-shadow:0 30px 80px -30px #000;' +
      'font:13px/1.75 -apple-system,"Segoe UI","Microsoft YaHei",sans-serif';

    box.innerHTML =
      '<div style="font-size:15px;font-weight:700;margin-bottom:12px">关于</div>' +
      row('版本', 'v' + (data.version || '-')) +
      row('WebView2', data.webview2 || '未安装（走浏览器兜底）') +
      row('系统', (data.os || '') + ' / ' + (data.arch || '')) +
      row('数据目录', data.dataDir || '-', true) +
      '<div style="display:flex;gap:8px;margin-top:18px">' +
      button('打开数据目录', 'data') + button('看日志', 'log') + button('关闭', 'close') +
      '</div>';

    mask.appendChild(box);
    document.body.appendChild(mask);

    mask.addEventListener('click', function (e) {
      var t = e.target && e.target.getAttribute && e.target.getAttribute('data-t');
      if (e.target === mask || t === 'close') {
        document.body.removeChild(mask);
        return;
      }
      if (t) {
        fetch('/__api/open', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ target: t })
        }).catch(function () {});
      }
    });
  }

  function load() {
    return fetch('/__api/info', { cache: 'no-store' }).then(function (r) { return r.json(); });
  }

  if (!chip) return;
  load().then(function (d) {
    cached = d;
    if (d && d.version) chip.textContent = 'v' + d.version;
  }).catch(function () {});

  chip.addEventListener('click', function () {
    if (cached) { show(cached); return; }
    load().then(show).catch(function () {
      show({ version: '未知', dataDir: '读取失败' });
    });
  });
})();