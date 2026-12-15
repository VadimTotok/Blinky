// --- TRANSLATION DICTIONARIES ---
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
    "btn.save": "Save",
    "btn.cancel": "Back",
    "settings.lang": "Language:",
    "settings.work": "Work time (min):",
    "settings.break": "Break time (sec):",
    "settings.afk": "AFK threshold (min):",
    "settings.autostart": "Run at system startup",
    "settings.invalid": "Please enter valid settings values.",
    "welcome.autostart_warning": "Autostart is enabled by default. You can disable it later in settings.",
    "overlay.phase1": "Follow the dot without turning your head",
    "overlay.phase2_title": "Look into the distance",
    "overlay.phase2_desc": "Find the furthest object in the room or outside the window.<br>Try to relax your eyes.",
    "overlay.skip": "Press Esc twice to skip",
    "stats.title": "Today's Stats",
    "stats.taken": "Breaks taken:",
    "stats.skipped": "Breaks skipped:",
    "stats.work": "Time worked:"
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
    "btn.save": "Сохранить",
    "btn.cancel": "Назад",
    "settings.lang": "Язык:",
    "settings.work": "Время работы (мин):",
    "settings.break": "Время перерыва (сек):",
    "settings.afk": "Порог AFK (мин):",
    "settings.autostart": "Запускать при входе в систему",
    "settings.invalid": "Пожалуйста, введите корректные значения настроек.",
    "welcome.autostart_warning": "Автозапуск включён по умолчанию. Вы сможете отключить его в настройках.",
    "overlay.phase1": "Следите за точкой, не поворачивая головы",
    "overlay.phase2_title": "Смотрите вдаль",
    "overlay.phase2_desc": "Найдите самый дальний объект в комнате или за окном.<br>Постарайтесь расслабить глаза.",
    "overlay.skip": "Нажмите Esc дважды, чтобы пропустить",
    "stats.title": "Статистика за сегодня",
    "stats.taken": "Сделано перерывов:",
    "stats.skipped": "Пропущено перерывов:",
    "stats.work": "Время работы:"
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
  } catch (error) {
    console.error('Initialization failed:', error);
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
    const isSelected = el.textContent.trim().toLowerCase() === (lang === 'en' ? 'english' : 'русский');
    el.classList.toggle('selected', isSelected);
  });
  document.getElementById('lang-options').classList.add('hidden');
  applyTranslations();
}

function applyTranslations() {
  document.querySelectorAll('[data-i18n]').forEach(el => {
    const key = el.getAttribute('data-i18n');
    const translation = i18n[currentLang]?.[key];
    if (translation === undefined) return;

    if (translation.includes('<br>')) {
      el.innerHTML = translation;
    } else {
      el.textContent = translation;
    }
  });
}

function updateButtonTexts() {
  const btnPause = document.getElementById('btn-pause');
  const btnBreak = document.getElementById('btn-break');
  const label = document.getElementById('state-label');

  if (currentState === 'paused') {
    label.setAttribute('data-i18n', 'state.paused');
    btnPause.setAttribute('data-i18n', 'btn.resume');
    btnBreak.setAttribute('data-i18n', 'btn.break');
  } else if (currentState === 'pre-break') {
    label.setAttribute('data-i18n', 'state.prebreak');
    btnPause.setAttribute('data-i18n', 'btn.pause');
    btnBreak.setAttribute('data-i18n', 'btn.skip');
  } else {
    label.setAttribute('data-i18n', 'state.work');
    btnPause.setAttribute('data-i18n', 'btn.pause');
    btnBreak.setAttribute('data-i18n', 'btn.break');
  }
  applyTranslations();
}

async function selectLanguage(lang) {
  try {
    await window.go.main.App.SetLanguage(lang);
    document.getElementById('welcome-screen').classList.add('hidden');
    document.getElementById('dashboard').classList.remove('hidden');
    applyLanguage(lang);
    startUIUpdates();
  } catch (error) { console.error('Failed to select language:', error); }
}

function toggleLangDropdown() {
  document.getElementById('lang-options').classList.toggle('hidden');
}

async function selectLangOption(lang) {
  try {
    await window.go.main.App.SetLanguage(lang);
    applyLanguage(lang);
  } catch (error) { console.error('Failed to change language:', error); }
}

document.addEventListener('click', (e) => {
  const dropdown = document.getElementById('lang-dropdown');
  if (dropdown && !dropdown.contains(e.target)) {
    document.getElementById('lang-options').classList.add('hidden');
  }
});

window.addEventListener('keydown', async (e) => {
  if (e.key !== 'Escape' || !isOverlayActive) return;
  const now = Date.now();
  if (now - lastEscTime < ESC_DOUBLE_PRESS_DELAY) {
    lastEscTime = 0;
    try { await window.go.main.App.SkipBreak(); } catch (error) {}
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
  } catch (error) {}
}

async function updateUI() {
  if (isSettingsOpen || isStatsOpen || isUpdatingUI) return;
  const welcomeScreen = document.getElementById('welcome-screen');
  if (!welcomeScreen.classList.contains('hidden')) return;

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
      document.body.style.background = '#1e1e1e';
      dashboard.classList.remove('hidden');
      document.getElementById('overlay').classList.add('hidden');
      document.getElementById('distance-mode').classList.add('hidden');
      stopAnimation();
    }

    const totalSecs = Math.max(0, Math.ceil(ns / 1_000_000_000));

    if (!isOverlayActive) {
      const minutes = Math.floor(totalSecs / 60).toString().padStart(2, '0');
      const seconds = (totalSecs % 60).toString().padStart(2, '0');
      document.getElementById('timer').textContent = `${minutes}:${seconds}`;

      const expectedLabel = currentState === 'paused' ? 'state.paused' : currentState === 'pre-break' ? 'state.prebreak' : 'state.work';
      if (document.getElementById('state-label').getAttribute('data-i18n') !== expectedLabel) {
        updateButtonTexts();
      }
    } else {
      if (totalSecs > 10) {
        document.getElementById('break-timer').textContent = totalSecs;
        document.getElementById('overlay').classList.remove('hidden');
        document.getElementById('distance-mode').classList.add('hidden');
      } else {
        document.getElementById('overlay').classList.add('hidden');
        document.getElementById('distance-mode').classList.remove('hidden');
        document.getElementById('distance-timer').textContent = totalSecs;
      }
    }
  } catch (error) {
    console.error('Failed to update UI:', error);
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
    ctx.shadowColor = '#4CAF50';
    ctx.fillStyle = '#8BC34A';
    ctx.beginPath();
    ctx.arc(x, y, 25, 0, Math.PI * 2);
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
  isSettingsOpen = !isSettingsOpen;
  if (isSettingsOpen && isStatsOpen) toggleStats(); // Закрываем статистику, если открыты настройки

  const dashboard = document.getElementById('dashboard');
  const settings = document.getElementById('settings-view');

  try {
    if (isSettingsOpen) {
      const s = await window.go.main.App.GetSettings();
      document.getElementById('set-work').value = s.workMin;
      document.getElementById('set-break').value = s.breakSec;
      document.getElementById('set-afk').value = s.afkMin;

      const isAutostart = await window.go.main.App.IsAutostartEnabled();
      document.getElementById('set-autostart').checked = isAutostart;

      dashboard.classList.add('hidden');
      settings.classList.remove('hidden');
      await window.go.main.App.ResizeWindow(320, 340);
    } else {
      dashboard.classList.remove('hidden');
      settings.classList.add('hidden');
      document.getElementById('lang-options').classList.add('hidden');
      await window.go.main.App.ResizeWindow(320, 240);
    }
  } catch (error) { console.error('Failed to toggle settings:', error); }
}

async function toggleStats() {
  isStatsOpen = !isStatsOpen;
  if (isStatsOpen && isSettingsOpen) toggleSettings(); // Закрываем настройки, если открыта статистика

  const dashboard = document.getElementById('dashboard');
  const statsView = document.getElementById('stats-view');

  try {
    if (isStatsOpen) {
      const s = await window.go.main.App.GetTodayStats();
      document.getElementById('stat-taken').textContent = s.breaksTaken;
      document.getElementById('stat-skipped').textContent = s.breaksSkipped;

      const hours = Math.floor(s.workSeconds / 3600);
      const mins = Math.floor((s.workSeconds % 3600) / 60);
      document.getElementById('stat-work').textContent = `${hours}h ${mins}m`;

      dashboard.classList.add('hidden');
      statsView.classList.remove('hidden');
      await window.go.main.App.ResizeWindow(320, 300);
    } else {
      dashboard.classList.remove('hidden');
      statsView.classList.add('hidden');
      await window.go.main.App.ResizeWindow(320, 240);
    }
  } catch (error) { console.error('Failed to toggle stats:', error); }
}

async function toggleAutostart() {
  const checkbox = document.getElementById('set-autostart');
  checkbox.checked = !checkbox.checked;
  try {
    await window.go.main.App.SetAutostart(checkbox.checked);
  } catch (error) { console.error('Failed to toggle autostart:', error); }
}

async function saveSettings() {
  const workTime = Number(document.getElementById('set-work').value);
  const breakTime = Number(document.getElementById('set-break').value);
  const afkThreshold = Number(document.getElementById('set-afk').value);

  const isValid = Number.isInteger(workTime) && workTime >= 1 &&
                  Number.isInteger(breakTime) && breakTime >= 1 &&
                  Number.isInteger(afkThreshold) && afkThreshold >= 0;

  if (!isValid) {
    alert(i18n[currentLang]['settings.invalid']);
    return;
  }

  try {
    await window.go.main.App.SaveSettings(workTime, breakTime, afkThreshold);
    await toggleSettings();
  } catch (error) { console.error('Failed to save settings:', error); }
}

async function togglePause() {
  try {
    if (currentState === 'paused') await window.go.main.App.Resume();
    else await window.go.main.App.Pause(30);
  } catch (error) {}
}

async function toggleBreak() {
  try {
    if (currentState === 'break' || currentState === 'pre-break') await window.go.main.App.SkipBreak();
    else await window.go.main.App.StartBreak();
  } catch (error) {}
}

async function skipWork() {
  try { await window.go.main.App.SkipWorkPhase(); } catch (error) {}
}

async function resetTimer() {
  try { await window.go.main.App.Reset(); } catch (error) {}
}

async function quitApp() {
  try { await window.go.main.App.Quit(); } catch (error) {}
}