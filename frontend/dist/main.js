// --- TRANSLATIONS ---
const i18n = {
  en: {
    "state.work": "WORK",
    "state.paused": "PAUSED",
    "state.prebreak": "PRE-BREAK",
    "btn.pause": "Pause",
    "btn.resume": "Resume",
    "btn.reset": "Reset",
    "btn.break": "Break",
    "btn.skip": "Skip",
    "btn.snooze": "Snooze 5m",
    "btn.save": "Save",
    "btn.cancel": "Cancel",
    "btn.back": "Back",
    "settings.title": "Settings",
    "settings.lang": "Language",
    "settings.work": "Work time (min)",
    "settings.break": "Break time (sec)",
    "settings.afk": "AFK threshold (min)",
    "settings.autostart": "Run at system startup",
    "settings.break_mode": "Break display",
    "settings.break_mode.fullscreen": "Fullscreen overlay",
    "settings.break_mode.compact": "Compact window",
    "settings.invalid": "Please enter valid settings values.",
    "welcome.autostart_warning": "Autostart is enabled by default. You can disable it later in settings.",
    "overlay.phase1": "Follow the dot without turning your head",
    "overlay.phase2_title": "Look into the distance",
    "overlay.phase2_desc": "Find the furthest object in the room or outside the window. Relax your eyes.",
    "overlay.skip": "Press Esc twice to skip",
    "stats.title": "Today",
    "stats.streak": "day streak",
    "stats.best": "Best",
    "stats.taken": "Taken",
    "stats.skipped": "Skipped",
    "stats.snoozed": "Snoozed",
    "stats.balance": "Time balance",
    "stats.work": "Screen time",
    "stats.break": "Break time",
    "stats.longest": "Longest session",
    "stats.heatmap": "Skips by hour",
    "stats.snooze_avg": "Avg snooze"
  },
  ru: {
    "state.work": "РАБОТА",
    "state.paused": "НА ПАУЗЕ",
    "state.prebreak": "СКОРО ПЕРЕРЫВ",
    "btn.pause": "Пауза",
    "btn.resume": "Продолжить",
    "btn.reset": "Сброс",
    "btn.break": "Перерыв",
    "btn.skip": "Пропустить",
    "btn.snooze": "Отложить 5м",
    "btn.save": "Сохранить",
    "btn.cancel": "Отмена",
    "btn.back": "Назад",
    "settings.title": "Настройки",
    "settings.lang": "Язык",
    "settings.work": "Время работы (мин)",
    "settings.break": "Время перерыва (сек)",
    "settings.afk": "Порог AFK (мин)",
    "settings.autostart": "Запускать при входе в систему",
    "settings.break_mode": "Режим перерыва",
    "settings.break_mode.fullscreen": "Полноэкранный оверлей",
    "settings.break_mode.compact": "Компактное окно",
    "settings.invalid": "Введите корректные значения.",
    "welcome.autostart_warning": "Автозапуск включён по умолчанию. Его можно отключить в настройках.",
    "overlay.phase1": "Следите за точкой, не поворачивая головы",
    "overlay.phase2_title": "Смотрите вдаль",
    "overlay.phase2_desc": "Найдите самый дальний объект в комнате или за окном. Расслабьте глаза.",
    "overlay.skip": "Нажмите Esc дважды, чтобы пропустить",
    "stats.title": "Сегодня",
    "stats.streak": "дней подряд",
    "stats.best": "Рекорд",
    "stats.taken": "Сделано",
    "stats.skipped": "Пропущено",
    "stats.snoozed": "Отложено",
    "stats.balance": "Баланс времени",
    "stats.work": "Время за экраном",
    "stats.break": "Время отдыха",
    "stats.longest": "Макс. сессия",
    "stats.heatmap": "Пропуски по часам",
    "stats.snooze_avg": "Среднее откладывание"
  }
};

let currentLang = 'en';
let currentState = 'working';
let isOverlayActive = false;
let isAnimating = false;
let isSettingsOpen = false;
let isStatsOpen = false;
let isUpdatingUI = false;
let audioCtx = null;
let lastPreBreakBeep = 0;
let lastEscTime = 0;
let uiUpdateInterval = null;
let animationFrameId = null;
let animationResizeHandler = null;

const UI_UPDATE_INTERVAL = 200;
const ESC_DOUBLE_PRESS_DELAY = 500;

window.addEventListener('DOMContentLoaded', async () => {
  try {
    const isFirst = await window.go.main.App.IsFirstLaunch();
    if (isFirst) {
      document.getElementById('welcome-screen').classList.remove('hidden');
      document.getElementById('dashboard').classList.add('hidden');
    } else {
      currentLang = await window.go.main.App.GetLanguage();
      document.getElementById('welcome-screen').classList.add('hidden');
      document.getElementById('dashboard').classList.remove('hidden');
      applyLanguage(currentLang);
      startUIUpdates();
    }
  } catch (e) {
    console.error('Init failed:', e);
  }
});

function startUIUpdates() {
  if (uiUpdateInterval !== null) return;
  uiUpdateInterval = setInterval(updateUI, UI_UPDATE_INTERVAL);
  updateUI();
}

function applyLanguage(lang) {
  if (!i18n[lang]) return;
  currentLang = lang;
  document.getElementById('current-lang-text').textContent = lang === 'en' ? 'English' : 'Русский';
  document.querySelectorAll('.select-option').forEach(el => {
    const isSel = el.textContent.trim().toLowerCase() === (lang === 'en' ? 'english' : 'русский');
    el.classList.toggle('selected', isSel);
  });
  document.getElementById('lang-options').classList.add('hidden');
  applyTranslations();
}

function applyTranslations() {
  document.querySelectorAll('[data-i18n]').forEach(el => {
    const key = el.getAttribute('data-i18n');
    const t = i18n[currentLang]?.[key];
    if (t === undefined) return;
    el.textContent = t;
  });
}

function updateButtonTexts() {
  const btnPause = document.getElementById('btn-pause');
  const btnBreak = document.getElementById('btn-break');
  const btnSnooze = document.getElementById('btn-snooze');
  const label = document.getElementById('state-label');

  if (currentState === 'paused') {
    label.setAttribute('data-i18n', 'state.paused');
    btnPause.setAttribute('data-i18n', 'btn.resume');
    btnBreak.setAttribute('data-i18n', 'btn.break');
    btnSnooze.classList.add('hidden');
  } else if (currentState === 'pre-break') {
    label.setAttribute('data-i18n', 'state.prebreak');
    btnPause.setAttribute('data-i18n', 'btn.pause');
    btnBreak.setAttribute('data-i18n', 'btn.skip');
    btnSnooze.classList.remove('hidden');
  } else {
    label.setAttribute('data-i18n', 'state.work');
    btnPause.setAttribute('data-i18n', 'btn.pause');
    btnBreak.setAttribute('data-i18n', 'btn.break');
    btnSnooze.classList.add('hidden');
  }
  applyTranslations();
}

async function selectLanguage(lang) {
  await window.go.main.App.SetLanguage(lang);
  document.getElementById('welcome-screen').classList.add('hidden');
  document.getElementById('dashboard').classList.remove('hidden');
  applyLanguage(lang);
  startUIUpdates();
}

function toggleLangDropdown() {
  document.getElementById('lang-options').classList.toggle('hidden');
}

async function selectLangOption(lang) {
  await window.go.main.App.SetLanguage(lang);
  applyLanguage(lang);
}

document.addEventListener('click', (e) => {
  const dd = document.getElementById('lang-dropdown');
  if (dd && !dd.contains(e.target)) {
    document.getElementById('lang-options').classList.add('hidden');
  }
});

window.addEventListener('keydown', async (e) => {
  if (e.key !== 'Escape' || !isOverlayActive) return;
  const now = Date.now();
  if (now - lastEscTime < ESC_DOUBLE_PRESS_DELAY) {
    lastEscTime = 0;
    try { await window.go.main.App.SkipBreak(); } catch (_) {}
  } else {
    lastEscTime = now;
  }
});

function playBeep() {
  try {
    if (!audioCtx) audioCtx = new (window.AudioContext || window.webkitAudioContext)();
    const osc = audioCtx.createOscillator();
    const gain = audioCtx.createGain();
    osc.type = 'sine';
    osc.frequency.setValueAtTime(600, audioCtx.currentTime);
    osc.frequency.exponentialRampToValueAtTime(800, audioCtx.currentTime + 0.1);
    gain.gain.setValueAtTime(0.1, audioCtx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.001, audioCtx.currentTime + 0.5);
    osc.connect(gain);
    gain.connect(audioCtx.destination);
    osc.start();
    osc.stop(audioCtx.currentTime + 0.5);
  } catch (_) {}
}

async function updateUI() {
  if (isSettingsOpen || isStatsOpen || isUpdatingUI) return;
  if (!document.getElementById('welcome-screen').classList.contains('hidden')) return;

  isUpdatingUI = true;
  try {
    const ns = await window.go.main.App.GetRemaining();
    currentState = await window.go.main.App.GetState();
    const dashboard = document.getElementById('dashboard');

    if (currentState === 'pre-break') {
      dashboard.classList.add('pre-break-active');
      const now = Date.now();
      if (now - lastPreBreakBeep > 2000) {
        playBeep();
        lastPreBreakBeep = now;
      }
    } else {
      dashboard.classList.remove('pre-break-active');
    }

    if (currentState === 'break' && !isOverlayActive) {
      isOverlayActive = true;
      document.body.style.background = '#0a0a0a';
      dashboard.classList.add('hidden');
      document.getElementById('overlay').classList.remove('hidden');
      document.getElementById('distance-mode').classList.add('hidden');
      startAnimation();
    } else if (currentState !== 'break' && isOverlayActive) {
      isOverlayActive = false;
      document.body.style.background = '#141414';
      dashboard.classList.remove('hidden');
      document.getElementById('overlay').classList.add('hidden');
      document.getElementById('distance-mode').classList.add('hidden');
      stopAnimation();
    }

    const totalSecs = Math.max(0, Math.ceil(ns / 1_000_000_000));

    if (!isOverlayActive) {
      const m = Math.floor(totalSecs / 60).toString().padStart(2, '0');
      const s = (totalSecs % 60).toString().padStart(2, '0');
      document.getElementById('timer').textContent = `${m}:${s}`;

      const expected = currentState === 'paused' ? 'state.paused'
        : currentState === 'pre-break' ? 'state.prebreak' : 'state.work';

      if (document.getElementById('state-label').getAttribute('data-i18n') !== expected) {
        updateButtonTexts();
      }
    } else {
      const phase2Threshold = 10;
      if (totalSecs > phase2Threshold) {
        document.getElementById('break-timer').textContent = totalSecs;
        document.getElementById('overlay').classList.remove('hidden');
        document.getElementById('distance-mode').classList.add('hidden');
      } else {
        document.getElementById('overlay').classList.add('hidden');
        document.getElementById('distance-mode').classList.remove('hidden');
        document.getElementById('distance-timer').textContent = totalSecs;
      }
    }
  } catch (e) {
    console.error('updateUI failed:', e);
  } finally {
    isUpdatingUI = false;
  }
}

function startAnimation() {
  if (isAnimating) return;
  isAnimating = true;
  const canvas = document.getElementById('overlay-canvas');
  const ctx = canvas.getContext('2d');

  animationResizeHandler = () => {
    canvas.width = window.innerWidth;
    canvas.height = window.innerHeight;
  };
  window.addEventListener('resize', animationResizeHandler);
  animationResizeHandler();

  let t = 0;
  function animate() {
    if (!isAnimating) return;
    t += 0.02;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    const x = canvas.width / 2 + Math.sin(t) * (canvas.width / 3);
    const y = canvas.height / 2 + Math.sin(t * 2) * (canvas.height / 3);
    ctx.shadowBlur = 20;
    ctx.shadowColor = '#10b981';
    ctx.fillStyle = '#10b981';
    ctx.beginPath();
    ctx.arc(x, y, 20, 0, Math.PI * 2);
    ctx.fill();
    animationFrameId = requestAnimationFrame(animate);
  }
  animate();
}

function stopAnimation() {
  isAnimating = false;
  if (animationFrameId !== null) {
    cancelAnimationFrame(animationFrameId);
    animationFrameId = null;
  }
  if (animationResizeHandler !== null) {
    window.removeEventListener('resize', animationResizeHandler);
    animationResizeHandler = null;
  }
}

async function toggleSettings() {
  if (isStatsOpen) await toggleStats();
  isSettingsOpen = !isSettingsOpen;
  const dashboard = document.getElementById('dashboard');
  const settings = document.getElementById('settings-view');

  if (isSettingsOpen) {
    const s = await window.go.main.App.GetSettings();
    document.getElementById('set-work').value = s.workMin;
    document.getElementById('set-break').value = s.breakSec;
    document.getElementById('set-afk').value = s.afkMin;
    document.getElementById('set-autostart').checked = await window.go.main.App.IsAutostartEnabled();
    document.querySelectorAll('input[name="break-mode"]').forEach(r => {
      r.checked = r.value === s.breakMode;
    });
    dashboard.classList.add('hidden');
    settings.classList.remove('hidden');
    await window.go.main.App.ResizeWindow(320, 420);
  } else {
    dashboard.classList.remove('hidden');
    settings.classList.add('hidden');
    document.getElementById('lang-options').classList.add('hidden');
    await window.go.main.App.ResizeWindow(320, 240);
  }
}

async function toggleStats() {
  if (isSettingsOpen) await toggleSettings();
  isStatsOpen = !isStatsOpen;
  const dashboard = document.getElementById('dashboard');
  const stats = document.getElementById('stats-view');

  if (isStatsOpen) {
    await refreshStats();
    dashboard.classList.add('hidden');
    stats.classList.remove('hidden');
    await window.go.main.App.ResizeWindow(340, 560);
  } else {
    dashboard.classList.remove('hidden');
    stats.classList.add('hidden');
    await window.go.main.App.ResizeWindow(320, 240);
  }
}

function fmtTime(totalSecs) {
  const h = Math.floor(totalSecs / 3600);
  const m = Math.floor((totalSecs % 3600) / 60);
  const s = totalSecs % 60;
  if (h > 0) return `${h}h ${m}m`;
  if (m > 0) return `${m}m ${s}s`;
  return `${s}s`;
}

function fmtDuration(secs) {
  const h = Math.floor(secs / 3600);
  const m = Math.floor((secs % 3600) / 60);
  return h > 0 ? `${h}h ${m}m` : `${m}m`;
}

async function refreshStats() {
  try {
    const s = await window.go.main.App.GetTodayStats();

    // Compliance circle
    const circle = document.getElementById('circle-progress');
    circle.style.setProperty('--pct', `${s.compliance}%`);
    document.getElementById('circle-inner').textContent = `${s.compliance}%`;

    // Streak
    document.getElementById('stat-streak').textContent = s.streak;
    document.getElementById('stat-best-streak').textContent = s.longestStreak;

    // Counts
    document.getElementById('stat-taken').textContent = s.breaksTaken;
    document.getElementById('stat-skipped').textContent = s.breaksSkipped;
    document.getElementById('stat-snoozed').textContent = s.breaksSnoozed;

    // Time balance
    document.getElementById('stat-work').textContent = fmtTime(s.workSeconds);
    document.getElementById('stat-break').textContent = fmtTime(s.breakSeconds);
    document.getElementById('stat-longest').textContent = fmtDuration(s.longestSession);
    document.getElementById('stat-snooze-avg').textContent = fmtTime(s.avgSnooze);

    // Heatmap
    const heatmap = document.getElementById('heatmap');
    heatmap.innerHTML = '';
    const counts = Object.values(s.skippedByHour || {});
    const max = Math.max(1, ...counts);
    for (let h = 0; h < 24; h++) {
      const key = String(h).padStart(2, '0');
      const count = s.skippedByHour[key] || 0;
      const cell = document.createElement('div');
      cell.className = 'heatmap-cell';
      if (count > 0) {
        const intensity = 0.25 + (count / max) * 0.75;
        cell.style.background = `rgba(239, 68, 68, ${intensity})`;
      }
      cell.title = `${key}:00 — ${count}`;
      heatmap.appendChild(cell);
    }
  } catch (e) {
    console.error('refreshStats failed:', e);
  }
}

async function toggleAutostart() {
  const cb = document.getElementById('set-autostart');
  cb.checked = !cb.checked;
  await window.go.main.App.SetAutostart(cb.checked);
}

async function saveSettings() {
  const workTime = Number(document.getElementById('set-work').value);
  const breakTime = Number(document.getElementById('set-break').value);
  const afkThreshold = Number(document.getElementById('set-afk').value);
  const modeEl = document.querySelector('input[name="break-mode"]:checked');
  const breakMode = modeEl ? modeEl.value : 'fullscreen';

  const valid = Number.isInteger(workTime) && workTime >= 1 &&
                Number.isInteger(breakTime) && breakTime >= 1 &&
                Number.isInteger(afkThreshold) && afkThreshold >= 0;
  if (!valid) {
    alert(i18n[currentLang]['settings.invalid']);
    return;
  }
  await window.go.main.App.SaveSettings(workTime, breakTime, afkThreshold, breakMode);
  await toggleSettings();
}

async function togglePause() {
  try {
    if (currentState === 'paused') await window.go.main.App.Resume();
    else await window.go.main.App.Pause(30);
  } catch (_) {}
}

async function toggleBreak() {
  try {
    if (currentState === 'break' || currentState === 'pre-break') {
      await window.go.main.App.SkipBreak();
    } else {
      await window.go.main.App.StartBreak();
    }
  } catch (_) {}
}

async function skipWork() {
  try { await window.go.main.App.SkipWorkPhase(); } catch (_) {}
}

async function snoozeBreak() {
  try { await window.go.main.App.Snooze(5); } catch (_) {}
}

async function resetTimer() {
  try { await window.go.main.App.Reset(); } catch (_) {}
}

async function quitApp() {
  try { await window.go.main.App.Quit(); } catch (_) {}
}