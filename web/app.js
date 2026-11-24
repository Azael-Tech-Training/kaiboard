/**
 * KAIBOARD — Keybr-Reverse-Engineered Touch Typing Engine
 * Real-Time Go + SSE + Modern ES6 Web Client
 */

// 1. Audio Synthesizer (Mechanical Key Click)
class SoundFX {
  constructor() {
    this.ctx = null;
    this.enabled = true;
  }

  init() {
    if (!this.ctx) {
      const AudioCtx = window.AudioContext || window.webkitAudioContext;
      if (AudioCtx) this.ctx = new AudioCtx();
    }
  }

  playKeyClick(isError = false) {
    if (!this.enabled) return;
    this.init();
    if (!this.ctx || this.ctx.state !== "running") return;

    const osc = this.ctx.createOscillator();
    const gain = this.ctx.createGain();

    if (isError) {
      // Error thud
      osc.type = "sawtooth";
      osc.frequency.setValueAtTime(140, this.ctx.currentTime);
      osc.frequency.exponentialRampToValueAtTime(60, this.ctx.currentTime + 0.08);
      gain.gain.setValueAtTime(0.15, this.ctx.currentTime);
      gain.gain.exponentialRampToValueAtTime(0.001, this.ctx.currentTime + 0.08);
      osc.connect(gain);
      gain.connect(this.ctx.destination);
      osc.start();
      osc.stop(this.ctx.currentTime + 0.08);
    } else {
      // Satisfying mechanical switch click
      const freq = 1200 + (Math.random() * 400 - 200);
      osc.type = "triangle";
      osc.frequency.setValueAtTime(freq, this.ctx.currentTime);
      osc.frequency.exponentialRampToValueAtTime(200, this.ctx.currentTime + 0.035);
      gain.gain.setValueAtTime(0.08, this.ctx.currentTime);
      gain.gain.exponentialRampToValueAtTime(0.001, this.ctx.currentTime + 0.035);
      osc.connect(gain);
      gain.connect(this.ctx.destination);
      osc.start();
      osc.stop(this.ctx.currentTime + 0.035);
    }
  }
}

// 2. ANSI Keyboard Layout Definition for SVG
const KEYBOARD_LAYOUT = [
  // Row 0
  [
    { code: "Backquote", label: "`", shift: "~", w: 38 },
    { code: "Digit1", label: "1", shift: "!", w: 38 },
    { code: "Digit2", label: "2", shift: "@", w: 38 },
    { code: "Digit3", label: "3", shift: "#", w: 38 },
    { code: "Digit4", label: "4", shift: "$", w: 38 },
    { code: "Digit5", label: "5", shift: "%", w: 38 },
    { code: "Digit6", label: "6", shift: "^", w: 38 },
    { code: "Digit7", label: "7", shift: "&", w: 38 },
    { code: "Digit8", label: "8", shift: "*", w: 38 },
    { code: "Digit9", label: "9", shift: "(", w: 38 },
    { code: "Digit0", label: "0", shift: ")", w: 38 },
    { code: "Minus", label: "-", shift: "_", w: 38 },
    { code: "Equal", label: "=", shift: "+", w: 38 },
    { code: "Backspace", label: "Backspace", w: 72 },
  ],
  // Row 1
  [
    { code: "Tab", label: "Tab", w: 52 },
    { code: "KeyQ", label: "Q", char: "q", w: 38 },
    { code: "KeyW", label: "W", char: "w", w: 38 },
    { code: "KeyE", label: "E", char: "e", w: 38 },
    { code: "KeyR", label: "R", char: "r", w: 38 },
    { code: "KeyT", label: "T", char: "t", w: 38 },
    { code: "KeyY", label: "Y", char: "y", w: 38 },
    { code: "KeyU", label: "U", char: "u", w: 38 },
    { code: "KeyI", label: "I", char: "i", w: 38 },
    { code: "KeyO", label: "O", char: "o", w: 38 },
    { code: "KeyP", label: "P", char: "p", w: 38 },
    { code: "BracketLeft", label: "[", shift: "{", w: 38 },
    { code: "BracketRight", label: "]", shift: "}", w: 38 },
    { code: "Backslash", label: "\\", shift: "|", w: 58 },
  ],
  // Row 2
  [
    { code: "CapsLock", label: "Caps Lock", w: 60 },
    { code: "KeyA", label: "A", char: "a", w: 38 },
    { code: "KeyS", label: "S", char: "s", w: 38 },
    { code: "KeyD", label: "D", char: "d", w: 38 },
    { code: "KeyF", label: "F", char: "f", w: 38 },
    { code: "KeyG", label: "G", char: "g", w: 38 },
    { code: "KeyH", label: "H", char: "h", w: 38 },
    { code: "KeyJ", label: "J", char: "j", w: 38 },
    { code: "KeyK", label: "K", char: "k", w: 38 },
    { code: "KeyL", label: "L", char: "l", w: 38 },
    { code: "Semicolon", label: ";", shift: ":", w: 38 },
    { code: "Quote", label: "'", shift: '"', w: 38 },
    { code: "Enter", label: "Enter", w: 76 },
  ],
  // Row 3
  [
    { code: "ShiftLeft", label: "Shift", w: 78 },
    { code: "KeyZ", label: "Z", char: "z", w: 38 },
    { code: "KeyX", label: "X", char: "x", w: 38 },
    { code: "KeyC", label: "C", char: "c", w: 38 },
    { code: "KeyV", label: "V", char: "v", w: 38 },
    { code: "KeyB", label: "B", char: "b", w: 38 },
    { code: "KeyN", label: "N", char: "n", w: 38 },
    { code: "KeyM", label: "M", char: "m", w: 38 },
    { code: "Comma", label: ",", shift: "<", w: 38 },
    { code: "Period", label: ".", shift: ">", w: 38 },
    { code: "Slash", label: "/", shift: "?", w: 38 },
    { code: "ShiftRight", label: "Shift", w: 86 },
  ],
  // Row 4
  [
    { code: "ControlLeft", label: "Ctrl", w: 56 },
    { code: "AltLeft", label: "Alt", w: 46 },
    { code: "Space", label: "", char: " ", w: 270 },
    { code: "AltRight", label: "Alt", w: 46 },
    { code: "ControlRight", label: "Ctrl", w: 56 },
  ],
];

// Map character to physical code
const CHAR_TO_CODE = {};
KEYBOARD_LAYOUT.flat().forEach(k => {
  if (k.char) CHAR_TO_CODE[k.char.toLowerCase()] = k.code;
  if (k.label && k.label.length === 1) CHAR_TO_CODE[k.label.toLowerCase()] = k.code;
  if (k.shift) CHAR_TO_CODE[k.shift] = k.code;
});
CHAR_TO_CODE[" "] = "Space";

// 3. Main Application Class
class KeybrApp {
  constructor() {
    this.sound = new SoundFX();
    this.lessonText = "";
    this.targetKey = "E";
    this.unlockedKeys = [];
    this.allKeys = [];
    this.charIndex = 0;
    this.charStatus = []; // 'pending' | 'hit' | 'miss'
    this.totalKeystrokes = 0;
    this.correctHits = 0;
    this.errorsCount = 0;
    this.startTime = null;
    this.timerInterval = null;
    this.sse = null;

    // DOM Elements
    this.textBuffer = document.getElementById("textBuffer");
    this.hiddenInput = document.getElementById("hiddenInput");
    this.focusOverlay = document.getElementById("focusOverlay");
    this.typingSection = document.getElementById("typingSection");
    this.keysStrip = document.getElementById("keysStrip");
    this.currentKeyBadge = document.getElementById("currentKeyBadge");
    this.calibrationStatus = document.getElementById("calibrationStatus");
    this.accuracyStreakText = document.getElementById("accuracyStreakText");
    this.dailyGoalFill = document.getElementById("dailyGoalFill");
    this.dailyGoalText = document.getElementById("dailyGoalText");
    this.metricSpeed = document.getElementById("metricSpeed");
    this.metricSpeedDelta = document.getElementById("metricSpeedDelta");
    this.metricAccuracy = document.getElementById("metricAccuracy");
    this.metricAccuracyDelta = document.getElementById("metricAccuracyDelta");
    this.metricScore = document.getElementById("metricScore");
    this.metricScoreDelta = document.getElementById("metricScoreDelta");
    this.sseDot = document.getElementById("sseDot");
    this.sseStatus = document.getElementById("sseStatus");
    this.keyboardSection = document.getElementById("keyboardSection");

    this.init();
  }

  async init() {
    this.renderSvgKeyboard();
    this.setupEventListeners();
    this.connectSSE();
    await this.fetchState();
    await this.loadNewLesson();
    this.focusInput();
  }

  // Render Scalable SVG Virtual Keyboard
  renderSvgKeyboard() {
    const group = document.getElementById("svgKeysGroup");
    group.innerHTML = "";

    const keyH = 34;
    const gap = 3;
    let curY = 0;

    KEYBOARD_LAYOUT.forEach((row, rowIdx) => {
      let curX = 0;
      row.forEach(key => {
        const g = document.createElementNS("http://www.w3.org/2000/svg", "g");
        g.setAttribute("class", "svg-key");
        g.setAttribute("id", `key-${key.code}`);
        g.setAttribute("transform", `translate(${curX}, ${curY})`);

        const rect = document.createElementNS("http://www.w3.org/2000/svg", "rect");
        rect.setAttribute("x", "0");
        rect.setAttribute("y", "0");
        rect.setAttribute("width", key.w);
        rect.setAttribute("height", keyH);
        rect.setAttribute("rx", "4");
        rect.setAttribute("ry", "4");
        g.appendChild(rect);

        // Primary text
        if (key.label) {
          const txt = document.createElementNS("http://www.w3.org/2000/svg", "text");
          txt.setAttribute("x", key.w / 2);
          txt.setAttribute("y", key.shift ? keyH - 8 : keyH / 2 + 5);
          txt.setAttribute("text-anchor", "middle");
          if (key.label.length > 2) txt.setAttribute("font-size", "10");
          txt.textContent = key.label;
          g.appendChild(txt);
        }

        // Shifted character if applicable
        if (key.shift) {
          const shiftTxt = document.createElementNS("http://www.w3.org/2000/svg", "text");
          shiftTxt.setAttribute("x", key.w / 2);
          shiftTxt.setAttribute("y", 12);
          shiftTxt.setAttribute("text-anchor", "middle");
          shiftTxt.setAttribute("font-size", "10");
          shiftTxt.textContent = key.shift;
          g.appendChild(shiftTxt);
        }

        group.appendChild(g);
        curX += key.w + gap;
      });
      curY += keyH + gap;
    });
  }

  setupEventListeners() {
    // Focus handling
    this.typingSection.addEventListener("click", () => this.focusInput());
    this.focusOverlay.addEventListener("click", () => this.focusInput());
    window.addEventListener("keydown", (e) => {
      if (document.activeElement !== this.hiddenInput && !e.metaKey && !e.ctrlKey) {
        this.focusInput();
      }
    });

    this.hiddenInput.addEventListener("blur", () => {
      this.focusOverlay.classList.remove("hidden");
    });
    this.hiddenInput.addEventListener("focus", () => {
      this.focusOverlay.classList.add("hidden");
    });

    // Keystroke input handling
    this.hiddenInput.addEventListener("keydown", (e) => this.handleKeyDown(e));

    // Toolbar buttons
    document.getElementById("btnReset").addEventListener("click", () => this.resetLesson());
    document.getElementById("btnSkip").addEventListener("click", () => this.loadNewLesson());
    document.getElementById("btnToggleKeyboard").addEventListener("click", () => {
      this.keyboardSection.classList.toggle("hidden-kb");
    });

    // Sound toggle
    const soundBtn = document.getElementById("soundToggle");
    const soundIcon = document.getElementById("soundIcon");
    soundBtn.addEventListener("click", () => {
      this.sound.enabled = !this.sound.enabled;
      soundIcon.textContent = this.sound.enabled ? "🔊" : "🔇";
    });

    // Theme toggle
    const themeBtn = document.getElementById("themeToggle");
    themeBtn.addEventListener("click", () => {
      const current = document.documentElement.getAttribute("data-theme") || "light";
      const next = current === "light" ? "dark" : "light";
      document.documentElement.setAttribute("data-theme", next);
    });

    // Settings trigger
    document.getElementById("btnSettings").addEventListener("click", () => {
      alert("Settings modal will be available in next phase.");
    });
    document.getElementById("btnTour").addEventListener("click", () => {
      alert("Touch Typing Practice: Type the highlighted words. The algorithm adapts to your weak spots.");
    });
  }

  focusInput() {
    this.sound.init();
    this.hiddenInput.focus();
    this.focusOverlay.classList.add("hidden");
  }

  connectSSE() {
    try {
      this.sse = new EventSource("/events");
      this.sse.onopen = () => {
        this.sseDot.classList.add("connected");
        this.sseStatus.textContent = "Live Connected";
      };
      this.sse.onerror = () => {
        this.sseDot.classList.remove("connected");
        this.sseStatus.textContent = "Disconnected";
      };
      this.sse.addEventListener("lesson:completed", (e) => {
        const payload = JSON.parse(e.data);
        this.updateStateView(payload.state);
      });
      this.sse.addEventListener("lesson:reset", (e) => {
        const payload = JSON.parse(e.data);
        this.updateStateView(payload);
      });
    } catch (err) {
      console.warn("SSE connection error:", err);
    }
  }

  async fetchState() {
    try {
      const res = await fetch("/api/state");
      if (res.ok) {
        const state = await res.json();
        this.updateStateView(state);
      }
    } catch (err) {
      console.error("Failed to fetch state:", err);
    }
  }

  async loadNewLesson() {
    try {
      const res = await fetch("/api/lesson");
      if (!res.ok) return;
      const data = await res.json();
      this.lessonText = data.text;
      this.targetKey = data.targetKey;
      this.unlockedKeys = data.unlockedKeys;
      this.allKeys = data.allKeys;

      this.charIndex = 0;
      this.charStatus = new Array(this.lessonText.length).fill("pending");
      this.totalKeystrokes = 0;
      this.correctHits = 0;
      this.errorsCount = 0;
      this.startTime = null;
      if (this.timerInterval) clearInterval(this.timerInterval);

      this.renderTextBuffer();
      this.renderKeysStrip();
      this.updateKeyboardTargetKey();
      this.focusInput();
    } catch (err) {
      console.error("Failed to load new lesson:", err);
    }
  }

  resetLesson() {
    this.charIndex = 0;
    this.charStatus = new Array(this.lessonText.length).fill("pending");
    this.totalKeystrokes = 0;
    this.correctHits = 0;
    this.errorsCount = 0;
    this.startTime = null;
    if (this.timerInterval) clearInterval(this.timerInterval);
    this.renderTextBuffer();
    this.updateKeyboardTargetKey();
    this.focusInput();
    fetch("/api/lesson/reset", { method: "POST" });
  }

  renderKeysStrip() {
    this.keysStrip.innerHTML = "";
    this.allKeys.forEach(k => {
      const span = document.createElement("span");
      const isUnlocked = this.unlockedKeys.includes(k);
      const isCurrent = (k === this.targetKey);

      let cls = "key-badge ";
      if (isCurrent) cls += "current";
      else if (isUnlocked) cls += "unlocked";
      else cls += "locked";

      span.className = cls;
      span.textContent = k;
      this.keysStrip.appendChild(span);
    });
  }

  renderTextBuffer() {
    this.textBuffer.innerHTML = "";
    const words = this.lessonText.split(" ");
    let globalIdx = 0;

    words.forEach((word, wIdx) => {
      const wordContainer = document.createElement("span");
      wordContainer.className = "word-token";

      for (let i = 0; i < word.length; i++) {
        const char = word[i];
        const span = document.createElement("span");
        span.className = "char-span";
        span.id = `char-${globalIdx}`;
        span.textContent = char;

        if (globalIdx < this.charIndex) {
          span.classList.add(this.charStatus[globalIdx] === "hit" ? "hit" : "miss");
        } else if (globalIdx === this.charIndex) {
          span.classList.add("cursor");
        }
        wordContainer.appendChild(span);
        globalIdx++;
      }

      // Space delimiter
      if (wIdx < words.length - 1) {
        const spaceSpan = document.createElement("span");
        spaceSpan.className = "char-span special-space";
        spaceSpan.id = `char-${globalIdx}`;
        spaceSpan.textContent = "␣";

        if (globalIdx < this.charIndex) {
          spaceSpan.classList.add(this.charStatus[globalIdx] === "hit" ? "hit" : "miss");
        } else if (globalIdx === this.charIndex) {
          spaceSpan.classList.add("cursor");
        }
        wordContainer.appendChild(spaceSpan);
        globalIdx++;
      }

      this.textBuffer.appendChild(wordContainer);
    });
  }

  updateKeyboardTargetKey() {
    // Clear previous target highlights
    document.querySelectorAll(".svg-key.target").forEach(el => el.classList.remove("target"));

    if (this.charIndex < this.lessonText.length) {
      const nextChar = this.lessonText[this.charIndex];
      const targetCode = CHAR_TO_CODE[nextChar.toLowerCase()] || (nextChar === " " ? "Space" : null);
      if (targetCode) {
        const keyEl = document.getElementById(`key-${targetCode}`);
        if (keyEl) keyEl.classList.add("target");
      }
    }
  }

  handleKeyDown(e) {
    // Ignore meta/ctrl shortcuts (except our custom resets)
    if (e.ctrlKey && e.key === "ArrowLeft") {
      e.preventDefault();
      this.resetLesson();
      return;
    }
    if (e.ctrlKey && e.key === "ArrowRight") {
      e.preventDefault();
      this.loadNewLesson();
      return;
    }
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === "Tab") {
      e.preventDefault();
      return;
    }

    // Ignore non-printable keys (Shift, CapsLock, Alt, etc.)
    if (e.key.length !== 1 && e.key !== "Backspace") return;
    e.preventDefault();

    // Start timer on first keystroke
    if (!this.startTime) {
      this.startTime = Date.now();
      this.timerInterval = setInterval(() => this.updateLiveMetrics(), 200);
    }

    const expectedChar = this.lessonText[this.charIndex];
    const typedChar = e.key;

    // Visual depression on keyboard
    const pressedKeyEl = document.getElementById(`key-${e.code}`);
    if (pressedKeyEl) {
      pressedKeyEl.classList.add("depressed");
      setTimeout(() => pressedKeyEl.classList.remove("depressed"), 120);
    }

    this.totalKeystrokes++;

    if (typedChar === expectedChar) {
      // Correct keystroke
      this.sound.playKeyClick(false);
      this.correctHits++;
      this.charStatus[this.charIndex] = "hit";

      const curSpan = document.getElementById(`char-${this.charIndex}`);
      if (curSpan) {
        curSpan.classList.remove("cursor", "miss");
        curSpan.classList.add("hit");
      }

      this.charIndex++;

      // Advance cursor
      if (this.charIndex < this.lessonText.length) {
        const nextSpan = document.getElementById(`char-${this.charIndex}`);
        if (nextSpan) nextSpan.classList.add("cursor");
        this.updateKeyboardTargetKey();
      } else {
        // Lesson Complete!
        this.finishLesson();
        return;
      }

      this.sendKeystrokeTelemetry(expectedChar, true);
    } else {
      // Mistake! Keybr strict behavior: flash error, stay on current char
      this.sound.playKeyClick(true);
      this.errorsCount++;
      this.charStatus[this.charIndex] = "miss";

      const curSpan = document.getElementById(`char-${this.charIndex}`);
      if (curSpan) curSpan.classList.add("miss");

      if (pressedKeyEl) {
        pressedKeyEl.classList.add("error-flash");
        setTimeout(() => pressedKeyEl.classList.remove("error-flash"), 250);
      }

      this.sendKeystrokeTelemetry(typedChar, false);
    }

    this.updateLiveMetrics();
  }

  updateLiveMetrics() {
    if (!this.startTime) return;
    const elapsedMinutes = (Date.now() - this.startTime) / 60000.0;
    const words = this.correctHits / 5.0;
    const wpm = elapsedMinutes > 0 ? (words / elapsedMinutes) : 0.0;
    const accuracy = this.totalKeystrokes > 0 ? ((this.correctHits / this.totalKeystrokes) * 100) : 100;

    this.metricSpeed.textContent = `${wpm.toFixed(1)}wpm`;
    this.metricAccuracy.textContent = `${Math.round(accuracy)}%`;
  }

  async sendKeystrokeTelemetry(key, hit) {
    try {
      const res = await fetch("/api/keystroke", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ key, hit })
      });
      if (res.ok) {
        const data = await res.json();
        this.accuracyStreakText.textContent = data.accuracyStreak > 0
          ? `Streak: ${data.accuracyStreak} keys without error.`
          : "No accuracy streaks.";
      }
    } catch (_) {}
  }

  async finishLesson() {
    if (this.timerInterval) clearInterval(this.timerInterval);
    const durationSecs = (Date.now() - this.startTime) / 1000.0;
    const elapsedMinutes = durationSecs / 60.0;
    const words = this.correctHits / 5.0;
    const wpm = elapsedMinutes > 0 ? (words / elapsedMinutes) : 0.0;
    const accuracy = this.totalKeystrokes > 0 ? ((this.correctHits / this.totalKeystrokes) * 100) : 100;
    const score = Math.max(0, Math.round(wpm * (accuracy / 100) * 8));

    const payload = {
      speedWpm: parseFloat(wpm.toFixed(1)),
      accuracy: parseFloat(accuracy.toFixed(1)),
      score: score,
      errors: this.errorsCount,
      totalKeys: this.totalKeystrokes,
      durationSecs: durationSecs,
    };

    try {
      const res = await fetch("/api/lesson/complete", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload)
      });
      if (res.ok) {
        const data = await res.json();
        this.updateStateView(data.state);
        if (data.unlockedNewKey) {
          alert(`🎉 Congratulations! You have calibrated '${this.targetKey}' and unlocked '${data.state.CurrentKey}'!`);
        }
      }
    } catch (err) {
      console.error("Failed to complete lesson:", err);
    }

    // Auto-advance to next lesson after a brief pause
    setTimeout(() => this.loadNewLesson(), 600);
  }

  updateStateView(state) {
    if (!state) return;
    this.metricSpeed.textContent = `${state.lastSpeed.toFixed(1)}wpm`;
    this.metricSpeedDelta.textContent = `(${state.speedDelta >= 0 ? "+" : ""}${state.speedDelta.toFixed(1)}wpm)`;

    this.metricAccuracy.textContent = `${Math.round(state.lastAccuracy)}%`;
    this.metricAccuracyDelta.textContent = `(${state.accuracyDelta >= 0 ? "+" : ""}${Math.round(state.accuracyDelta)}%)`;

    this.metricScore.textContent = `${state.lastScore}`;
    this.metricScoreDelta.textContent = `(${state.scoreDelta >= 0 ? "+" : ""}${state.scoreDelta})`;

    this.currentKeyBadge.textContent = state.currentKey;
    this.calibrationStatus.textContent = state.calibrationMessage || "Not calibrated, need more samples.";

    this.accuracyStreakText.textContent = state.accuracyStreak > 0
      ? `Streak: ${state.accuracyStreak} keys without error.`
      : "No accuracy streaks.";

    const goalPercent = Math.min(100, Math.round(state.dailyGoalProgress || 0));
    this.dailyGoalFill.style.width = `${goalPercent}%`;
    this.dailyGoalText.textContent = `${goalPercent}% / ${state.dailyGoalMinutes || 30} minutes`;
  }
}

// Bootstrap Application on DOM Ready
document.addEventListener("DOMContentLoaded", () => {
  window.kaiboard = new KeybrApp();
});
