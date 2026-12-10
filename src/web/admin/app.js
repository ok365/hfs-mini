(function () {
  var locales = {};
  var langs = [];
  var currentLang = localStorage.getItem('hfs_admin_lang') || '';
  var currentTheme = localStorage.getItem('hfs_admin_theme') ||
    (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light');
  var state = { settings: {}, routes: [], ips: ['127.0.0.1'], main_port: 3000 };
  var editingId = null;

  function matchLang(tag) {
    var t = String(tag || '').toLowerCase().split(/[,;]/)[0].replace(/_/g, '-');
    if (t.indexOf('zh') === 0) {
      return (t.indexOf('tw') > -1 || t.indexOf('hk') > -1 || t.indexOf('hant') > -1) ? 'zh-TW' : 'zh-CN';
    }
    var list = ['en', 'ja', 'ko', 'es', 'fr', 'de', 'pt', 'ru', 'it', 'nl', 'pl', 'tr', 'vi', 'th', 'id', 'ar', 'hi', 'uk'];
    for (var i = 0; i < list.length; i++) {
      if (t === list[i] || t.indexOf(list[i] + '-') === 0) return list[i];
    }
    return 'en';
  }

  function t(key) {
    return (locales[currentLang] && locales[currentLang][key]) || (locales['en'] && locales['en'][key]) || key;
  }

  function copyText(text) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      return navigator.clipboard.writeText(text).catch(function () { fallbackCopy(text); });
    }
    fallbackCopy(text);
  }
  function fallbackCopy(text) {
    var ta = document.createElement('textarea');
    ta.value = text;
    ta.setAttribute('readonly', '');
    ta.style.position = 'fixed';
    ta.style.left = '-9999px';
    document.body.appendChild(ta);
    ta.select();
    try { document.execCommand('copy'); } catch (e) {}
    document.body.removeChild(ta);
  }

  function toast(msg) {
    var el = document.getElementById('toast');
    el.textContent = msg;
    el.classList.add('show');
    setTimeout(function () { el.classList.remove('show'); }, 2200);
  }

  function applyTheme(th) {
    currentTheme = th;
    document.documentElement.setAttribute('data-theme', th);
    document.getElementById('themeBtn').textContent = th === 'dark' ? '☀️' : '🌙';
  }

  function brandName() {
    if (currentLang === 'zh-CN') return 'HFS Mini 服务器';
    if (currentLang === 'en') return 'HFS Mini Server';
    return 'HFS Mini';
  }

  function updateVersionBrand() {
    var ver = (state && state.version) ? String(state.version).split('.').slice(0, 3).join('.') : '1.5.1';
    var label = brandName() + ' v' + ver;
    document.title = label;
    document.getElementById('appVersionBadge').textContent = 'v' + ver;
    document.getElementById('footerVersion').textContent = label;
    var updEl = document.getElementById('footerUpdateLink');
    if (updEl) {
      var u = state && state.update_info;
      if (u && u.has_update && u.latest_version) {
        updEl.href = u.release_url || 'https://github.com/ok365/hfs-mini/releases/';
        updEl.textContent = t('new_version_available') + ' v' + u.latest_version;
        updEl.style.display = 'inline-block';
      } else {
        updEl.style.display = 'none';
      }
    }
  }

  function applyI18n() {
    document.querySelectorAll('[data-i18n]').forEach(function (el) {
      el.textContent = t(el.getAttribute('data-i18n'));
    });
    document.getElementById('pathInput').placeholder = t('path_placeholder');
    var qrInp = document.getElementById('qrTextInput');
    if (qrInp) qrInp.placeholder = t('qr_input_placeholder');
    updateVersionBrand();
    renderRoutes();
  }

  function api(path, opts) {
    return fetch('api/' + path, opts).then(function (r) {
      return r.json().then(function (data) {
        if (!r.ok) throw new Error(data.error || 'Error');
        return data;
      });
    });
  }

  function activeProtoAndPort(dedicatedPort) {
    var protoSel = document.getElementById('protoPreviewSelect');
    var useHTTPS = protoSel && protoSel.value === 'https' && state.https_port > 0;
    if (dedicatedPort) {
      return { proto: 'http', port: dedicatedPort };
    }
    return useHTTPS ? { proto: 'https', port: state.https_port } : { proto: 'http', port: state.main_port };
  }

  function isLoopbackIP(ip) {
    return !ip || ip === '127.0.0.1' || ip === 'localhost' || ip === '::1' || ip.indexOf('127.') === 0;
  }

  function shareIP() {
    var ips = (state && state.ips) || [];
    for (var i = 0; i < ips.length; i++) {
      if (!isLoopbackIP(ips[i])) return ips[i];
    }
    return ips[0] || '127.0.0.1';
  }

  function routeURL(r, overrideIP) {
    var ip = overrideIP || shareIP();
    if (r.mode === 'dedicated') {
      var port = r.actual_port || r.port || state.main_port;
      return 'http://' + ip + ':' + port + '/';
    }
    var pp = activeProtoAndPort(0);
    return pp.proto + '://' + ip + ':' + pp.port + '/' + encodeURIComponent(r.prefix) + '/';
  }

  function escapeHTML(s) {
    return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
  }

  function formatShortPath(p, maxLen) {
    var s = String(p || '');
    maxLen = maxLen || 32;
    if (s.length <= maxLen) return s;
    var head = Math.max(8, Math.floor((maxLen - 3) * 0.42));
    var tail = Math.max(10, maxLen - 3 - head);
    return s.slice(0, head) + '...' + s.slice(s.length - tail);
  }

  var COPY_SVG = '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><rect x="5.5" y="5.5" width="8" height="8" rx="1.2"/><path d="M10.5 5.5V3.7A1.2 1.2 0 0 0 9.3 2.5H3.7A1.2 1.2 0 0 0 2.5 3.7v5.6a1.2 1.2 0 0 0 1.2 1.2h1.8"/></svg>';
  var QR_SVG = '<svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M2 2h5v5H2V2zm1.5 1.5v2h2v-2h-2zM9 2h5v5H9V2zm1.5 1.5v2h2v-2h-2zM2 9h5v5H2V9zm1.5 1.5v2h2v-2h-2zM9 9h2v2H9V9zm3 0h2v2h-2V9zm-1.5 2h2v3h-2v-3zm-1.5 1.5h1.5V14H9v-1.5zm3.5 0H14V14h-1.5v-1.5z"/></svg>';

  function urlIconBtns(u) {
    return '<button type="button" class="url-icon-btn" data-copy-url="' + escapeHTML(u) + '" title="' + escapeHTML(t('btn_copy_link')) + '">' + COPY_SVG + '</button>' +
      '<button type="button" class="url-icon-btn" data-qr-url="' + escapeHTML(u) + '" title="' + escapeHTML(t('show_qr')) + '">' + QR_SVG + '</button>';
  }

  function renderRoutes() {
    var tbody = document.getElementById('routesTbody');
    var empty = document.getElementById('emptyRoutes');
    if (!state.routes || state.routes.length === 0) {
      tbody.innerHTML = '';
      empty.style.display = 'block';
      return;
    }
    empty.style.display = 'none';
    var ips = (state && state.ips) || ['127.0.0.1'];
    var localIp = ips.find(function (ip) { return isLoopbackIP(ip); }) || '127.0.0.1';
    var lanIps = ips.filter(function (ip) { return !isLoopbackIP(ip); });

    var html = '';
    state.routes.forEach(function (r) {
      var u1 = routeURL(r, localIp);
      var urlHtml = '<div class="url-lines"><div class="url-line"><a class="url-link" data-route-id="' + r.id + '" href="' + escapeHTML(u1) + '" target="_blank" rel="noopener">' + escapeHTML(u1) + '</a>' + urlIconBtns(u1) + '</div>';
      if (lanIps.length > 0) {
        var u2 = routeURL(r, lanIps[0]);
        var moreHtml = '';
        if (lanIps.length > 1) {
          var allIps = [localIp].concat(lanIps);
          var popRows = allIps.map(function (ip) {
            var u = routeURL(r, ip);
            return '<div class="url-pop-item"><a data-route-id="' + r.id + '" href="' + escapeHTML(u) + '" target="_blank" rel="noopener">' + escapeHTML(u) + '</a>' +
              '<span style="display:inline-flex;gap:2px;flex-shrink:0;">' + urlIconBtns(u) + '</span></div>';
          }).join('');
          moreHtml = '<div class="url-more"><button type="button" class="url-more-btn">' + escapeHTML(t('btn_more')) + ' (' + allIps.length + ')</button>' +
            '<div class="url-more-pop">' + popRows + '</div></div>';
        }
        urlHtml += '<div class="url-line"><a class="url-link" data-route-id="' + r.id + '" href="' + escapeHTML(u2) + '" target="_blank" rel="noopener">' + escapeHTML(u2) + '</a>' + urlIconBtns(u2) + moreHtml + '</div>';
      }
      urlHtml += '</div>';

      var portShow = r.mode === 'dedicated' ? (r.actual_port || r.port) : state.main_port;
      var statusCls = r.enabled ? 'ok' : 'stop';
      var statusTxt = r.enabled ? t('status_running') : t('status_stopped');
      var modeTxt = r.mode === 'dedicated' ? t('mode_dedicated') : t('mode_shared');
      html += '<tr>' +
        '<td><div><strong>' + escapeHTML(r.mode === 'dedicated' ? '/' : '/' + r.prefix + '/') + '</strong></div>' +
        urlHtml + '</td>' +
        '<td><a href="#" class="path-link" data-act="reveal" data-id="' + r.id + '" title="' + escapeHTML(t('btn_open_dir') + ': ' + r.path) + '">' +
          '<span>' + escapeHTML(formatShortPath(r.path, 32)) + '</span>' +
          '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M6.5 3.5H3.5a1 1 0 0 0-1 1v8a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1v-3"/><path d="M9.5 2.5h4v4"/><path d="M13.5 2.5L7.5 8.5"/></svg>' +
        '</a></td>' +
        '<td><div><strong>' + portShow + '</strong></div><div><small style="color:var(--muted)">' + escapeHTML(modeTxt) + '</small></div></td>' +
        '<td><span class="badge ' + statusCls + '">' + escapeHTML(statusTxt) + '</span></td>' +
        '<td><div class="ops">' +
          '<button type="button" class="primary" data-act="open" data-id="' + r.id + '">' + escapeHTML(t('btn_open_url')) + '</button>' +
          '<button type="button" data-act="toggle" data-id="' + r.id + '">' + escapeHTML(r.enabled ? t('btn_stop') : t('btn_start')) + '</button>' +
          '<div class="ops-more">' +
            '<button type="button" class="ops-more-btn">' + escapeHTML(t('btn_more')) + ' ▾</button>' +
            '<div class="ops-more-pop">' +
              '<button type="button" data-act="edit" data-id="' + r.id + '">' + escapeHTML(t('btn_edit')) + '</button>' +
              '<button type="button" class="danger" data-act="del" data-id="' + r.id + '">' + escapeHTML(t('btn_delete')) + '</button>' +
            '</div>' +
          '</div>' +
        '</div></td>' +
      '</tr>';
    });
    tbody.innerHTML = html;
  }

  function renderState(data) {
    state = data;
    if (data.version) {
      updateVersionBrand();
    }
    if (data.homepage) {
      var hp = document.getElementById('footerHomepage');
      hp.href = data.homepage;
      hp.textContent = data.homepage;
    }
    var s = data.settings;
    document.getElementById('chkPasteStart').checked = !!s.auto_start_on_paste;
    document.getElementById('chkAutoOpen').checked = !!s.auto_open_on_start;
    document.getElementById('setStartPort').value = s.start_port || 3000;
    document.getElementById('setAdminPath').value = s.admin_path || '/admin*/';
    document.getElementById('setFileIPMode').value = s.file_ip_mode || 'local';
    document.getElementById('setCacheMode').value = s.cache_mode || 'none';
    document.getElementById('setRateLimitKB').value = s.rate_limit_kb || 0;
    document.getElementById('setHTTPSMode').value = s.https_mode || 'off';
    document.getElementById('setHTTPSPort').value = s.https_port || 3443;
    document.getElementById('setTLSCertFile').value = s.tls_cert_file || '';
    document.getElementById('setTLSKeyFile').value = s.tls_key_file || '';
    document.getElementById('setACMEDomain').value = s.acme_domain || '';
    document.getElementById('setACMEEmail').value = s.acme_email || '';
    updateHTTPSFields(s.https_mode || 'off', data.https_port > 0);
    var protoSel = document.getElementById('protoPreviewSelect');
    if (data.https_port > 0) {
      protoSel.style.display = 'inline-block';
      if (location.protocol === 'https:') protoSel.value = 'https';
    } else {
      protoSel.style.display = 'none';
      protoSel.value = 'http';
    }
    document.getElementById('setAutoStart').checked = !!s.auto_start;
    document.getElementById('setSilentStart').checked = !!s.silent_start;
    document.getElementById('setEnableCORS').checked = s.enable_cors !== false;
    document.getElementById('setEnableSAB').checked = !!s.enable_sab;
    document.getElementById('setEnableAccessLog').checked = !!s.enable_access_log;
    document.getElementById('setEnableUpdateCheck').checked = !s.disable_update_check;
    document.getElementById('setAdminRemote').checked = !!s.admin_allow_remote;
    document.getElementById('cacheWarn').style.display = s.cache_mode === 'strong' ? 'block' : 'none';
    document.getElementById('remoteWarn').style.display = s.admin_allow_remote ? 'block' : 'none';

    renderRoutes();
  }

  function loadAll() {
    api('i18n').then(function (d) {
      locales = d.bundles || {};
      langs = d.languages || [];
      if (!currentLang) currentLang = matchLang(navigator.language);
      if (!locales[currentLang]) currentLang = 'en';
      if (localStorage.getItem('hfs_admin_lang')) {
        document.cookie = 'hfs_admin_lang=' + encodeURIComponent(currentLang) + '; path=/; max-age=31536000';
      }

      var langSel = document.getElementById('langSelect');
      langSel.innerHTML = '';
      langs.forEach(function (l) {
        var o = document.createElement('option');
        o.value = l.code; o.textContent = l.name;
        if (l.code === currentLang) o.selected = true;
        langSel.appendChild(o);
      });
      applyI18n();
      return api('state');
    }).then(renderState).catch(function (e) { toast(e.message); });
  }

  function addPath() {
    var raw = document.getElementById('pathInput').value.trim();
    if (!raw) return;
    var mode = document.getElementById('modeSelect').value;
    var port = Number(document.getElementById('dedicatedPortInput').value) || 0;
    var disableIndex = !document.getElementById('chkEnableIndex').checked;
    var disableUpload = !document.getElementById('chkEnableUpload').checked;
    var disableDelete = !document.getElementById('chkEnableDelete').checked;
    api('routes', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ raw_path: raw, mode: mode, port: port, disable_index: disableIndex, disable_upload: disableUpload, disable_delete: disableDelete })
    }).then(function (res) {
      document.getElementById('pathInput').value = '';
      renderState(res.state);
      if (res.duplicate) {
        toast(t('err_duplicate_dir'));
      }
      if (state.settings.auto_open_on_start && res.open_url) {
        window.open(res.open_url, '_blank');
      }
    }).catch(function (e) { toast(e.message); });
  }

  document.getElementById('addBtn').addEventListener('click', addPath);
  document.getElementById('pickFolderBtn').addEventListener('click', function () {
    api('pick-folder', { method: 'POST' }).then(function (res) {
      if (res && res.path) {
        document.getElementById('pathInput').value = res.path;
        if (document.getElementById('chkPasteStart').checked) {
          addPath();
        }
      }
    }).catch(function (e) { toast(e.message); });
  });
  document.getElementById('pathInput').addEventListener('keydown', function (e) {
    if (e.key === 'Enter') addPath();
  });
  document.getElementById('pathInput').addEventListener('paste', function () {
    if (document.getElementById('chkPasteStart').checked) {
      setTimeout(addPath, 30);
    }
  });
  document.getElementById('modeSelect').addEventListener('change', function (e) {
    document.getElementById('dedicatedPortInput').style.display = e.target.value === 'dedicated' ? 'inline-block' : 'none';
  });

  function saveQuickToggle() {
    var s = Object.assign({}, state.settings, {
      auto_start_on_paste: document.getElementById('chkPasteStart').checked,
      auto_open_on_start: document.getElementById('chkAutoOpen').checked
    });
    api('settings', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(s)
    }).then(renderState).catch(function (e) { toast(e.message); });
  }
  document.getElementById('chkPasteStart').addEventListener('change', saveQuickToggle);
  document.getElementById('chkAutoOpen').addEventListener('change', saveQuickToggle);

  function updateHTTPSFields(mode, active) {
    document.getElementById('httpsPortWrap').style.display = mode !== 'off' ? 'flex' : 'none';
    document.getElementById('tlsCertWrap').style.display = mode === 'custom' ? 'flex' : 'none';
    document.getElementById('tlsKeyWrap').style.display = mode === 'custom' ? 'flex' : 'none';
    document.getElementById('acmeDomainWrap').style.display = (mode === 'acme' || mode === 'self') ? 'flex' : 'none';
    document.getElementById('acmeEmailWrap').style.display = mode === 'acme' ? 'flex' : 'none';
    document.getElementById('downloadSelfCertBtn').style.display = (mode === 'self' && active) ? 'inline-block' : 'none';
  }

  document.getElementById('setHTTPSMode').addEventListener('change', function (e) {
    updateHTTPSFields(e.target.value, state.https_port > 0 && state.settings.https_mode === e.target.value);
  });
  document.getElementById('protoPreviewSelect').addEventListener('change', renderRoutes);

  document.getElementById('setAdminRemote').addEventListener('change', function (e) {
    document.getElementById('remoteWarn').style.display = e.target.checked ? 'block' : 'none';
  });
  document.getElementById('setCacheMode').addEventListener('change', function (e) {
    document.getElementById('cacheWarn').style.display = e.target.value === 'strong' ? 'block' : 'none';
  });

  document.getElementById('saveSettingsBtn').addEventListener('click', function () {
    var payload = {
      start_port: Number(document.getElementById('setStartPort').value) || 3000,
      admin_path: document.getElementById('setAdminPath').value,
      file_ip_mode: document.getElementById('setFileIPMode').value,
      auto_start: document.getElementById('setAutoStart').checked,
      silent_start: document.getElementById('setSilentStart').checked,
      enable_cors: document.getElementById('setEnableCORS').checked,
      cache_mode: document.getElementById('setCacheMode').value,
      enable_sab: document.getElementById('setEnableSAB').checked,
      enable_access_log: document.getElementById('setEnableAccessLog').checked,
      disable_update_check: !document.getElementById('setEnableUpdateCheck').checked,
      rate_limit_kb: Math.max(0, Number(document.getElementById('setRateLimitKB').value) || 0),
      https_mode: document.getElementById('setHTTPSMode').value,
      https_port: Number(document.getElementById('setHTTPSPort').value) || 3443,
      tls_cert_file: document.getElementById('setTLSCertFile').value.trim(),
      tls_key_file: document.getElementById('setTLSKeyFile').value.trim(),
      acme_domain: document.getElementById('setACMEDomain').value.trim(),
      acme_email: document.getElementById('setACMEEmail').value.trim(),
      admin_allow_remote: document.getElementById('setAdminRemote').checked,
      auto_start_on_paste: document.getElementById('chkPasteStart').checked,
      auto_open_on_start: document.getElementById('chkAutoOpen').checked
    };
    api('settings', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    }).then(function (res) {
      var oldAdmin = state.settings.admin_path;
      var oldPort = state.main_port;
      renderState(res);
      toast(t('saved_ok'));
      if ((oldPort && res.main_port !== oldPort) || (oldAdmin && res.settings.admin_path !== oldAdmin)) {
        location.href = location.protocol + '//' + location.hostname + ':' + res.main_port + res.settings.admin_path;
      }
    }).catch(function (e) { toast(e.message); });
  });

  function closeAllMenus(except) {
    document.querySelectorAll('.url-more.open, .ops-more.open').forEach(function (el) {
      if (el !== except) el.classList.remove('open');
    });
  }
  document.addEventListener('click', function (e) {
    if (!e.target.closest || !e.target.closest('.url-more, .ops-more')) closeAllMenus(null);
  });

  document.getElementById('routesTbody').addEventListener('click', function (e) {
    var copyIcon = e.target.closest ? e.target.closest('.url-icon-btn[data-copy-url]') : null;
    if (copyIcon) {
      copyText(copyIcon.getAttribute('data-copy-url') || '');
      toast(t('copied_ok'));
      return;
    }
    var qrIcon = e.target.closest ? e.target.closest('.url-icon-btn[data-qr-url]') : null;
    if (qrIcon) {
      closeAllMenus(null);
      openQrModalDirect(qrIcon.getAttribute('data-qr-url') || '');
      return;
    }
    var moreBtn = e.target.closest ? e.target.closest('.url-more-btn, .ops-more-btn') : null;
    if (moreBtn) {
      var wrap = moreBtn.parentElement;
      var wasOpen = wrap.classList.contains('open');
      closeAllMenus(wrap);
      wrap.classList.toggle('open', !wasOpen);
      return;
    }
    var routeUrlLink = e.target.closest ? e.target.closest('a[data-route-id]') : null;
    if (routeUrlLink) {
      var rid = routeUrlLink.getAttribute('data-route-id');
      var targetRoute = state.routes.find(function (r) { return r.id === rid; });
      if (targetRoute && !targetRoute.enabled) {
        e.preventDefault();
        toast(t('err_route_stopped'));
        return;
      }
    }
    var btn = e.target.closest ? e.target.closest('[data-act]') : e.target;
    if (!btn || !btn.getAttribute) return;
    if (btn.tagName === 'A') e.preventDefault();
    closeAllMenus(null);
    var act = btn.getAttribute('data-act');
    var id = btn.getAttribute('data-id');
    if (!act || !id) return;
    var route = state.routes.find(function (r) { return r.id === id; });
    if (!route) return;

    if (act === 'open') {
      if (!route.enabled) {
        toast(t('err_route_stopped'));
        return;
      }
      window.open(routeURL(route, shareIP()), '_blank');
    } else if (act === 'reveal') {
      api('routes/' + id + '/reveal', { method: 'POST' }).catch(function (e) { toast(e.message); });
    } else if (act === 'copy') {
      copyText(routeURL(route, shareIP()));
      toast(t('copied_ok'));
    } else if (act === 'qr') {
      openQrModal(id);
    } else if (act === 'toggle') {
      api('routes/' + id + '/toggle', { method: 'POST' }).then(renderState).catch(function (e) { toast(e.message); });
    } else if (act === 'del') {
      if (!confirm(t('confirm_delete'))) return;
      api('routes/' + id, { method: 'DELETE' }).then(renderState).catch(function (e) { toast(e.message); });
    } else if (act === 'edit') {
      editingId = id;
      document.getElementById('editPath').value = route.path;
      document.getElementById('editPrefix').value = route.prefix;
      document.getElementById('editMode').value = route.mode;
      document.getElementById('editPort').value = route.port || state.main_port;
      document.getElementById('editEnableIndex').checked = !route.disable_index;
      document.getElementById('editNoDotfiles').checked = !!route.hide_dotfiles;
      document.getElementById('editEnableUpload').checked = !route.disable_upload;
      document.getElementById('editEnableDelete').checked = !route.disable_delete;
      document.getElementById('editEnableRename').checked = !route.disable_rename;
      document.getElementById('editModal').style.display = 'flex';
    }
  });

  function buildAdminQrUrl() {
    var ip = document.getElementById('qrIpSelect').value || '127.0.0.1';
    var pp = activeProtoAndPort(0);
    return pp.proto + '://' + ip + ':' + pp.port + (state.settings.admin_path || '/admin*/');
  }

  function renderQRToImg(imgEl, text) {
    if (!window.qrcode) return;
    if (!text) {
      imgEl.removeAttribute('src');
      return;
    }
    try {
      window.qrcode.stringToBytes = window.qrcode.stringToBytesFuncs['UTF-8'];
      var qr = window.qrcode(0, 'M');
      qr.addData(text);
      qr.make();
      imgEl.src = qr.createDataURL(6, 2);
    } catch (e) {
      imgEl.removeAttribute('src');
    }
  }

  function refreshQrModal() {
    var u = buildAdminQrUrl();
    document.getElementById('qrTextInput').value = u;
    renderQRToImg(document.getElementById('qrModalImg'), u);
  }

  function openQrModalAdmin() {
    document.getElementById('qrIpField').style.display = 'flex';
    var ipSel = document.getElementById('qrIpSelect');
    ipSel.innerHTML = '';
    (state.ips || ['127.0.0.1']).forEach(function (ip) {
      var o = document.createElement('option');
      o.value = ip; o.textContent = ip;
      ipSel.appendChild(o);
    });
    ipSel.value = shareIP();
    refreshQrModal();
    document.getElementById('qrModal').style.display = 'flex';
  }

  function openQrModalDirect(url) {
    document.getElementById('qrIpField').style.display = 'none';
    document.getElementById('qrTextInput').value = url;
    renderQRToImg(document.getElementById('qrModalImg'), url);
    document.getElementById('qrModal').style.display = 'flex';
  }

  document.getElementById('openQrModalBtn').addEventListener('click', openQrModalAdmin);
  document.getElementById('revealAppBtn').addEventListener('click', function () {
    api('reveal-app', { method: 'POST' }).catch(function (e) { toast(e.message); });
  });
  document.getElementById('quitAppBtn').addEventListener('click', function () {
    if (!confirm(t('confirm_quit_app'))) return;
    api('quit', { method: 'POST' }).then(function () {
      try {
        window.open('', '_self');
        window.close();
      } catch (e) {}
      document.body.innerHTML =
        '<div style="display:flex;align-items:center;justify-content:center;min-height:100vh;font-family:system-ui,sans-serif;color:var(--muted,#666);padding:24px;text-align:center;">' +
        escapeHTML(t('app_exited_msg')) +
        '</div>';
    }).catch(function (e) { toast(e.message); });
  });
  document.getElementById('qrIpSelect').addEventListener('change', refreshQrModal);
  document.getElementById('qrTextInput').addEventListener('input', function (e) {
    renderQRToImg(document.getElementById('qrModalImg'), e.target.value);
  });
  document.getElementById('qrCloseBtn').addEventListener('click', function () {
    document.getElementById('qrModal').style.display = 'none';
  });
  document.getElementById('qrCopyBtn').addEventListener('click', function () {
    copyText(document.getElementById('qrTextInput').value);
    toast(t('copied_ok'));
  });

  function appendMimeRow(ext, ct) {
    var row = document.createElement('div');
    row.className = 'rule-row';
    row.innerHTML =
      '<input type="text" class="mime-ext" placeholder=".unityweb" value="' + escapeHTML(ext || '') + '">' +
      '<input type="text" class="mime-ct" placeholder="application/wasm" value="' + escapeHTML(ct || '') + '">' +
      '<button type="button" class="danger row-del">✕</button>';
    row.querySelector('.row-del').addEventListener('click', function () { row.remove(); });
    document.getElementById('mimeRows').appendChild(row);
  }

  function appendHeaderRow(rule) {
    var row = document.createElement('div');
    row.className = 'rule-row';
    var checked = rule.enabled !== false ? 'checked' : '';
    row.innerHTML =
      '<input type="checkbox" class="hdr-en" ' + checked + '>' +
      '<input type="text" class="hdr-pat" placeholder="* / *.wasm / /dist/*" value="' + escapeHTML(rule.pattern || '*') + '">' +
      '<input type="text" class="hdr-name" placeholder="Header-Name" value="' + escapeHTML(rule.name || '') + '">' +
      '<input type="text" class="hdr-val" placeholder="Header-Value" value="' + escapeHTML(rule.value || '') + '">' +
      '<button type="button" class="danger row-del">✕</button>';
    row.querySelector('.row-del').addEventListener('click', function () { row.remove(); });
    document.getElementById('headerRows').appendChild(row);
  }

  document.getElementById('openHeadersModalBtn').addEventListener('click', function () {
    var mBox = document.getElementById('mimeRows');
    var hBox = document.getElementById('headerRows');
    mBox.innerHTML = '';
    hBox.innerHTML = '';
    (state.settings.custom_mimes || []).forEach(function (m) { appendMimeRow(m.ext, m.content_type); });
    (state.settings.custom_headers || []).forEach(function (h) { appendHeaderRow(h); });
    document.getElementById('headersModal').style.display = 'flex';
  });
  document.getElementById('addMimeRowBtn').addEventListener('click', function () { appendMimeRow('', ''); });
  document.getElementById('addHeaderRowBtn').addEventListener('click', function () { appendHeaderRow({ enabled: true, pattern: '*', name: '', value: '' }); });
  document.getElementById('headersCancelBtn').addEventListener('click', function () {
    document.getElementById('headersModal').style.display = 'none';
  });
  document.getElementById('headersSaveBtn').addEventListener('click', function () {
    var mimes = [];
    document.querySelectorAll('#mimeRows .rule-row').forEach(function (row) {
      var ext = row.querySelector('.mime-ext').value.trim();
      var ct = row.querySelector('.mime-ct').value.trim();
      if (ext && ct) mimes.push({ ext: ext, content_type: ct });
    });
    var headers = [];
    document.querySelectorAll('#headerRows .rule-row').forEach(function (row) {
      var name = row.querySelector('.hdr-name').value.trim();
      if (!name) return;
      headers.push({
        enabled: row.querySelector('.hdr-en').checked,
        pattern: row.querySelector('.hdr-pat').value.trim() || '*',
        name: name,
        value: row.querySelector('.hdr-val').value
      });
    });
    api('headers', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ custom_mimes: mimes, custom_headers: headers })
    }).then(function (res) {
      document.getElementById('headersModal').style.display = 'none';
      renderState(res);
      toast(t('saved_ok'));
    }).catch(function (e) { toast(e.message); });
  });

  document.getElementById('editCancelBtn').addEventListener('click', function () {
    document.getElementById('editModal').style.display = 'none';
  });
  document.getElementById('editSaveBtn').addEventListener('click', function () {
    if (!editingId) return;
    api('routes/' + editingId, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        path: document.getElementById('editPath').value,
        prefix: document.getElementById('editPrefix').value,
        mode: document.getElementById('editMode').value,
        port: Number(document.getElementById('editPort').value) || 0,
        disable_index: !document.getElementById('editEnableIndex').checked,
        hide_dotfiles: document.getElementById('editNoDotfiles').checked,
        disable_upload: !document.getElementById('editEnableUpload').checked,
        disable_delete: !document.getElementById('editEnableDelete').checked,
        disable_rename: !document.getElementById('editEnableRename').checked
      })
    }).then(function (res) {
      document.getElementById('editModal').style.display = 'none';
      renderState(res);
      toast(t('saved_ok'));
    }).catch(function (e) { toast(e.message); });
  });

  document.getElementById('langSelect').addEventListener('change', function (e) {
    currentLang = e.target.value;
    localStorage.setItem('hfs_admin_lang', currentLang);
    document.cookie = 'hfs_admin_lang=' + encodeURIComponent(currentLang) + '; path=/; max-age=31536000';
    applyI18n();
    api('language', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ language: currentLang })
    }).catch(function () {});
  });
  document.getElementById('themeBtn').addEventListener('click', function () {
    var next = currentTheme === 'dark' ? 'light' : 'dark';
    localStorage.setItem('hfs_admin_theme', next);
    applyTheme(next);
  });

  applyTheme(currentTheme);
  loadAll();
})();
