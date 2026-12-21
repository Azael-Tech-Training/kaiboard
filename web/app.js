/**
 * KAIBOARD — Touch Typing + Bookmark Quests, Checkpoints & Rabbit Holes
 * Real-Time Go + SSE + Modern ES6 Web Client
 */

const EXAMPLE_URL = "https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/";
const EXAMPLE_X_URL = "https://x.com/danhollick/status/2126247678971437136";
const EXAMPLE_PDF_URL = "https://www.cs.unc.edu/techreports/86-020.pdf";

// 1. Audio Synthesizer (Mechanical Key Click + Gamelogy Chimes)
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

  playDiscoveryChime() {
    if (!this.enabled) return;
    this.init();
    if (!this.ctx || this.ctx.state !== "running") return;

    const now = this.ctx.currentTime;
    [523.25, 659.25].forEach((freq, idx) => {
      const osc = this.ctx.createOscillator();
      const gain = this.ctx.createGain();
      osc.type = "sine";
      osc.frequency.setValueAtTime(freq, now + idx * 0.07);
      gain.gain.setValueAtTime(0.08, now + idx * 0.07);
      gain.gain.exponentialRampToValueAtTime(0.001, now + idx * 0.07 + 0.16);
      osc.connect(gain);
      gain.connect(this.ctx.destination);
      osc.start(now + idx * 0.07);
      osc.stop(now + idx * 0.07 + 0.16);
    });
  }

  playCheckpointCleared() {
    if (!this.enabled) return;
    this.init();
    if (!this.ctx || this.ctx.state !== "running") return;

    const now = this.ctx.currentTime;
    [523.25, 659.25, 783.99, 1046.5].forEach((freq, idx) => {
      const osc = this.ctx.createOscillator();
      const gain = this.ctx.createGain();
      osc.type = "triangle";
      osc.frequency.setValueAtTime(freq, now + idx * 0.08);
      gain.gain.setValueAtTime(0.09, now + idx * 0.08);
      gain.gain.exponentialRampToValueAtTime(0.001, now + idx * 0.08 + 0.22);
      osc.connect(gain);
      gain.connect(this.ctx.destination);
      osc.start(now + idx * 0.08);
      osc.stop(now + idx * 0.08 + 0.22);
    });
  }
}

// 2. ANSI Keyboard Layout Definition for SVG (58 keys)
const KEYBOARD_LAYOUT = [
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
  [
    { code: "ControlLeft", label: "Ctrl", w: 56 },
    { code: "AltLeft", label: "Alt", w: 46 },
    { code: "Space", label: "", char: " ", w: 270 },
    { code: "AltRight", label: "Alt", w: 46 },
    { code: "ControlRight", label: "Ctrl", w: 56 },
  ],
];

const CHAR_TO_CODE = {};
KEYBOARD_LAYOUT.flat().forEach((k) => {
  if (k.char) CHAR_TO_CODE[k.char.toLowerCase()] = k.code;
  if (k.label && k.label.length === 1) CHAR_TO_CODE[k.label.toLowerCase()] = k.code;
  if (k.shift) CHAR_TO_CODE[k.shift] = k.code;
});
CHAR_TO_CODE[" "] = "Space";

// 3. Main Application Class
class KeybrApp {
  constructor() {
    this.sound = new SoundFX();
    this.mode = "practice"; // "practice" | "bookmarks"
    this.practiceSource = "keybr"; // "keybr" | "bookmark"

    // Auth & Mobile Viewport state
    this.authEnabled = false;
    this.authenticated = true;
    this.currentUser = null;
    this.mobileQuery = window.matchMedia("(max-width: 768px)");
    this.isMobile = this.mobileQuery.matches;

    // Practice state
    this.lessonText = "";
    this.targetKey = "E";
    this.unlockedKeys = [];
    this.allKeys = [];
    this.currentStreak = 0;
    this.latestGamelogy = null;

    // Bookmark Quest, Folders & Explorer state
    this.bookmarks = [];
    this.folders = ["Inbox"];
    this.fileTree = [];
    this.collapsedFolders = new Set();
    this.explorerOpen = false;
    this.activeBookmark = null;
    this.breadcrumbs = [];
    this.discoveredInRun = new Set();
    this.bookmarkFilter = "all";
    this.libraryCollapsed = false;
    this.activeLightboxImage = null;
    this.activeOutputBookmarkId = null;

    // Shared Typing Engine state
    this.charIndex = 0;
    this.charStatus = [];
    this.totalKeystrokes = 0;
    this.correctHits = 0;
    this.errorsCount = 0;
    this.startTime = null;
    this.timerInterval = null;
    this.sse = null;

    // DOM Elements — Header, Auth, Explorer & Modes
    this.appWorkspace = document.getElementById("appWorkspace");
    this.authGate = document.getElementById("authGate");
    this.authGateError = document.getElementById("authGateError");
    this.btnGoogleLogin = document.getElementById("btnGoogleLogin");
    this.accountMenu = document.getElementById("accountMenu");
    this.accountAvatar = document.getElementById("accountAvatar");
    this.accountInitials = document.getElementById("accountInitials");
    this.accountEmail = document.getElementById("accountEmail");
    this.btnLogout = document.getElementById("btnLogout");
    this.explorerBackdrop = document.getElementById("explorerBackdrop");
    this.mobileTypingNotice = document.getElementById("mobileTypingNotice");
    this.btnToggleExplorer = document.getElementById("btnToggleExplorer");
    this.btnCloseExplorer = document.getElementById("btnCloseExplorer");
    this.vscodeExplorer = document.getElementById("vscodeExplorer");
    this.btnNewFolder = document.getElementById("btnNewFolder");
    this.newFolderForm = document.getElementById("newFolderForm");
    this.newFolderInput = document.getElementById("newFolderInput");
    this.explorerTree = document.getElementById("explorerTree");
    this.tabPractice = document.getElementById("tabPractice");
    this.tabBookmarks = document.getElementById("tabBookmarks");
    this.tabBookmarksCount = document.getElementById("tabBookmarksCount");
    this.bookmarksView = document.getElementById("bookmarksView");
    this.bookmarksKpiStrip = document.getElementById("bookmarksKpiStrip");
    this.practiceWorkspace = document.getElementById("practiceWorkspace");
    this.practiceSourceBar = document.getElementById("practiceSourceBar");
    this.btnSourceKeybr = document.getElementById("btnSourceKeybr");
    this.btnSourceBookmark = document.getElementById("btnSourceBookmark");
    this.sourceBookmarkLabel = document.getElementById("sourceBookmarkLabel");
    this.practiceSourceHost = document.getElementById("practiceSourceHost");
    this.btnSwitchBookmark = document.getElementById("btnSwitchBookmark");
    this.docBufferHeader = document.getElementById("docBufferHeader");
    this.docFormatPill = document.getElementById("docFormatPill");
    this.practiceOnlyRowKeys = document.getElementById("practiceOnlyRowKeys");
    this.practiceOnlyRowCurrent = document.getElementById("practiceOnlyRowCurrent");
    this.bookmarksPanel = document.getElementById("bookmarksPanel");
    this.gadgetsRail = document.getElementById("gadgetsRail");
    this.gadgetsRailCount = document.getElementById("gadgetsRailCount");
    this.imageArtifactsDeck = document.getElementById("imageArtifactsDeck");
    this.imageArtifactsSummary = document.getElementById("imageArtifactsSummary");
    this.imageArtifactsGrid = document.getElementById("imageArtifactsGrid");
    this.rabbitHoleDeck = document.getElementById("rabbitHoleDeck");
    this.easterEggsDeck = document.getElementById("easterEggsDeck");
    this.easterEggsCount = document.getElementById("easterEggsCount");
    this.easterEggsList = document.getElementById("easterEggsList");
    this.uselessTagGadget = document.getElementById("uselessTagGadget");

    // DOM Elements — Lightbox & Output File Viewer Modals
    this.imageLightboxModal = document.getElementById("imageLightboxModal");
    this.btnCloseLightbox = document.getElementById("btnCloseLightbox");
    this.lightboxTitle = document.getElementById("lightboxTitle");
    this.lightboxImage = document.getElementById("lightboxImage");
    this.lightboxCaption = document.getElementById("lightboxCaption");
    this.lightboxClaimForm = document.getElementById("lightboxClaimForm");
    this.imageNoteInput = document.getElementById("imageNoteInput");
    this.btnClaimImage = document.getElementById("btnClaimImage");
    this.outputViewerModal = document.getElementById("outputViewerModal");
    this.outputFilePath = document.getElementById("outputFilePath");
    this.outputFileContent = document.getElementById("outputFileContent");
    this.btnCopyOutput = document.getElementById("btnCopyOutput");
    this.btnOpenQuestFromOutput = document.getElementById("btnOpenQuestFromOutput");
    this.btnCloseOutputViewer = document.getElementById("btnCloseOutputViewer");
    this.infoModal = document.getElementById("infoModal");
    this.infoModalIcon = document.getElementById("infoModalIcon");
    this.infoModalTitle = document.getElementById("infoModalTitle");
    this.infoModalBody = document.getElementById("infoModalBody");
    this.btnCloseInfoModal = document.getElementById("btnCloseInfoModal");
    this.toastRegion = document.getElementById("toastRegion");

    // DOM Elements — Gamelogy HUD
    this.hudLevel = document.getElementById("hudLevel");
    this.hudRank = document.getElementById("hudRank");
    this.hudXpFill = document.getElementById("hudXpFill");
    this.hudXpText = document.getElementById("hudXpText");
    this.hudCombo = document.getElementById("hudCombo");
    this.badgesStrip = document.getElementById("badgesStrip");

    // DOM Elements — Bookmarks, Library, Checkpoints & Rabbit Holes
    this.bookmarkForm = document.getElementById("bookmarkForm");
    this.bookmarkUrlInput = document.getElementById("bookmarkUrlInput");
    this.bookmarkFolderSelect = document.getElementById("bookmarkFolderSelect");
    this.bookmarkScrapeBtn = document.getElementById("bookmarkScrapeBtn");
    this.bookmarkQueueBtn = document.getElementById("bookmarkQueueBtn");
    this.bookmarkExampleBtn = document.getElementById("bookmarkExampleBtn");
    this.bookmarkExampleXBtn = document.getElementById("bookmarkExampleXBtn");
    this.bookmarkExamplePdfBtn = document.getElementById("bookmarkExamplePdfBtn");
    this.bookmarkStatus = document.getElementById("bookmarkStatus");
    this.bookmarksOverview = document.getElementById("bookmarksOverview");
    this.bookmarkFilters = document.getElementById("bookmarkFilters");
    this.btnToggleLibrary = document.getElementById("btnToggleLibrary");
    this.libraryOverallBar = document.getElementById("libraryOverallBar");
    this.libraryOverallFill = document.getElementById("libraryOverallFill");
    this.libraryOverallStats = document.getElementById("libraryOverallStats");
    this.bookmarkList = document.getElementById("bookmarkList");
    this.questHud = document.getElementById("questHud");
    this.rabbitHoleBreadcrumbs = document.getElementById("rabbitHoleBreadcrumbs");
    this.checkpointStagePill = document.getElementById("checkpointStagePill");
    this.checkpointTitle = document.getElementById("checkpointTitle");
    this.checkpointXpPill = document.getElementById("checkpointXpPill");
    this.checkpointMap = document.getElementById("checkpointMap");
    this.btnPrevCheckpoint = document.getElementById("btnPrevCheckpoint");
    this.btnNextCheckpoint = document.getElementById("btnNextCheckpoint");
    this.checkpointBanner = document.getElementById("checkpointBanner");
    this.bannerStars = document.getElementById("bannerStars");
    this.bannerHeading = document.getElementById("bannerHeading");
    this.bannerXp = document.getElementById("bannerXp");
    this.bannerBadges = document.getElementById("bannerBadges");
    this.btnBannerNext = document.getElementById("btnBannerNext");
    this.rabbitHoleGrid = document.getElementById("rabbitHoleGrid");
    this.rabbitHoleSummary = document.getElementById("rabbitHoleSummary");

    // DOM Elements — Core Typing & Metrics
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
    this.restorePreferences();
    this.renderSvgKeyboard();
    this.setupEventListeners();
    this.applyViewportMode(false);

    const isAuthed = await this.checkAuth();
    if (!isAuthed) {
      return;
    }

    this.connectSSE();
    await this.fetchState();
    await this.refreshFileTree();

    if (this.isMobile) {
      await this.switchMode("bookmarks", { persist: false });
      return;
    }

    const savedMode = this.readPref("kaiboard.mode");
    const savedSource = this.readPref("kaiboard.practiceSource");
    if (savedMode === "bookmarks") {
      await this.switchMode("bookmarks");
    } else if (savedSource === "bookmark" && this.bookmarks.length > 0) {
      this.practiceSource = "bookmark";
      await this.switchMode("practice", { persist: false });
    } else {
      this.practiceSource = "keybr";
      await this.switchMode("practice", { persist: false });
    }
  }

  isBookmarkPractice() {
    return this.mode === "practice" && this.practiceSource === "bookmark" && Boolean(this.activeBookmark);
  }

  async checkAuth() {
    const params = new URLSearchParams(window.location.search);
    const authErrCode = params.get("auth_error");
    if (authErrCode) {
      params.delete("auth_error");
      const cleanUrl = window.location.pathname + (params.toString() ? `?${params.toString()}` : "");
      window.history.replaceState({}, "", cleanUrl);
    }

    try {
      const res = await fetch("/api/auth/me", { cache: "no-store" });
      if (!res.ok) {
        return true;
      }
      const data = await res.json();
      this.authEnabled = Boolean(data.authEnabled);
      this.authenticated = Boolean(data.authenticated);
      this.currentUser = data.user || null;

      if (data.loginUrl && this.btnGoogleLogin) {
        this.btnGoogleLogin.setAttribute("href", data.loginUrl);
      }

      if (this.authEnabled && !this.authenticated) {
        this.showAuthGate(this.formatAuthError(authErrCode));
        return false;
      }

      this.hideAuthGate(this.authEnabled ? this.currentUser : null);
      return true;
    } catch (err) {
      console.error("Failed to check auth:", err);
      return true;
    }
  }

  formatAuthError(code) {
    if (!code) return "";
    const messages = {
      access_denied: "Google sign-in was cancelled. Try again when ready.",
      invalid_state: "Your sign-in session expired. Please try signing in again.",
      state_expired: "Your sign-in session expired. Please try signing in again.",
      oauth_not_configured: "Google OAuth is not configured on this server yet.",
      unverified_email: "Please use a Google account with a verified email address.",
      token_exchange_failed: "Could not complete sign-in with Google. Please try again.",
      userinfo_failed: "Could not read your Google profile. Please try again.",
    };
    return messages[code] || `Sign-in failed (${code}). Please try again.`;
  }

  showAuthGate(errorMessage = "") {
    this.authenticated = false;
    document.body.classList.add("auth-locked");
    this.authGate.classList.remove("hidden");
    this.appWorkspace.classList.add("hidden");
    this.accountMenu.classList.add("hidden");
    this.hiddenInput.blur();

    if (errorMessage) {
      this.authGateError.textContent = errorMessage;
      this.authGateError.classList.remove("hidden");
    } else {
      this.authGateError.textContent = "";
      this.authGateError.classList.add("hidden");
    }
  }

  hideAuthGate(user) {
    this.authenticated = true;
    document.body.classList.remove("auth-locked");
    this.authGate.classList.add("hidden");
    this.appWorkspace.classList.remove("hidden");

    if (user && this.authEnabled) {
      this.accountMenu.classList.remove("hidden");
      const label = user.email || user.name || "Signed in";
      this.accountEmail.textContent = label;
      this.accountEmail.title = user.name ? `${user.name} (${user.email})` : label;

      const initial = (user.name || user.email || "U").trim().charAt(0).toUpperCase() || "U";
      this.accountInitials.textContent = initial;

      if (user.picture) {
        this.accountAvatar.src = user.picture;
        this.accountAvatar.alt = user.name || label;
        this.accountAvatar.classList.remove("hidden");
        this.accountInitials.classList.add("hidden");
      } else {
        this.accountAvatar.classList.add("hidden");
        this.accountInitials.classList.remove("hidden");
      }
    } else {
      this.accountMenu.classList.add("hidden");
    }
  }

  async logout() {
    try {
      await fetch("/auth/logout", { method: "POST" });
    } catch (err) {
      console.error("Logout failed:", err);
    }
    if (this.sse) {
      try { this.sse.close(); } catch (_) {}
      this.sse = null;
    }
    this.currentUser = null;
    this.bookmarks = [];
    this.activeBookmark = null;
    this.fileTree = [];
    this.lessonText = "";
    this.toggleExplorer(false);
    this.showAuthGate("");
  }

  applyViewportMode(handleModeSwitch = true) {
    this.isMobile = this.mobileQuery.matches;
    document.body.classList.toggle("mobile-mode", this.isMobile);
    if (this.mobileTypingNotice) {
      this.mobileTypingNotice.classList.toggle("hidden", !this.isMobile);
    }
    if (this.bookmarkScrapeBtn) {
      this.bookmarkScrapeBtn.textContent = this.isMobile ? "Save Bookmark" : "Add & Practice";
    }

    if (this.isMobile) {
      this.hiddenInput.disabled = true;
      this.hiddenInput.blur();
      this.focusOverlay.classList.add("hidden");
      if (this.libraryCollapsed) {
        this.libraryCollapsed = false;
        this.applyLibraryCollapsedState();
      }
      if (handleModeSwitch && this.authenticated && this.mode !== "bookmarks") {
        this.switchMode("bookmarks", { persist: false });
      }
    } else {
      this.hiddenInput.disabled = false;
      if (this.explorerBackdrop) {
        this.explorerBackdrop.classList.add("hidden");
      }
    }
    this.applyExplorerState();
  }

  readPref(key) {
    try {
      return window.localStorage.getItem(key);
    } catch (_) {
      return null;
    }
  }

  writePref(key, value) {
    try {
      window.localStorage.setItem(key, value);
    } catch (_) {}
  }

  restorePreferences() {
    const savedTheme = this.readPref("kaiboard.theme");
    if (savedTheme === "dark" || savedTheme === "light") {
      document.documentElement.setAttribute("data-theme", savedTheme);
    }
    const savedSound = this.readPref("kaiboard.sound");
    if (savedSound === "off") {
      this.sound.enabled = false;
      const soundIcon = document.getElementById("soundIcon");
      if (soundIcon) soundIcon.textContent = "🔇";
    }
    const savedCollapsed = this.readPref("kaiboard.libraryCollapsed");
    if (savedCollapsed === "1") {
      this.libraryCollapsed = true;
      this.applyLibraryCollapsedState();
    }
    const savedExplorer = this.readPref("kaiboard.explorerOpen");
    if (savedExplorer === "1") {
      this.explorerOpen = true;
      this.applyExplorerState();
    }
  }

  applyLibraryCollapsedState() {
    this.bookmarkList.classList.toggle("hidden", this.libraryCollapsed);
    this.bookmarkFilters.classList.toggle("hidden", this.libraryCollapsed);
    this.btnToggleLibrary.textContent = this.libraryCollapsed ? "Show List" : "Hide List";
  }

  applyExplorerState() {
    this.vscodeExplorer.classList.toggle("hidden", !this.explorerOpen);
    this.btnToggleExplorer.classList.toggle("active", this.explorerOpen);
    if (this.explorerBackdrop) {
      this.explorerBackdrop.classList.toggle("hidden", !(this.explorerOpen && this.isMobile));
    }
  }

  async toggleExplorer(forceState = null) {
    this.explorerOpen = forceState !== null ? Boolean(forceState) : !this.explorerOpen;
    this.writePref("kaiboard.explorerOpen", this.explorerOpen ? "1" : "0");
    this.applyExplorerState();
    if (this.explorerOpen) {
      await this.refreshFileTree();
    }
  }

  isAnyModalOpen() {
    return (
      !this.imageLightboxModal.classList.contains("hidden") ||
      !this.outputViewerModal.classList.contains("hidden") ||
      (this.infoModal && !this.infoModal.classList.contains("hidden"))
    );
  }

  openInfoModal(icon, title, bodyHTML) {
    if (!this.infoModal) return;
    this.infoModalIcon.textContent = icon;
    this.infoModalTitle.textContent = title;
    this.infoModalBody.innerHTML = bodyHTML;
    this.infoModal.classList.remove("hidden");
    this.btnCloseInfoModal.focus();
  }

  closeInfoModal() {
    if (this.infoModal) this.infoModal.classList.add("hidden");
  }

  showToast(message, variant = "default") {
    if (!this.toastRegion) return;
    const toast = document.createElement("div");
    toast.className = `toast-item${variant === "success" ? " toast-success" : ""}`;
    toast.textContent = message;
    this.toastRegion.appendChild(toast);
    setTimeout(() => {
      toast.classList.add("toast-leaving");
      setTimeout(() => toast.remove(), 220);
    }, 2600);
  }

  // Render Scalable SVG Virtual Keyboard
  renderSvgKeyboard() {
    const group = document.getElementById("svgKeysGroup");
    group.innerHTML = "";

    const keyH = 34;
    const gap = 3;
    let curY = 0;

    KEYBOARD_LAYOUT.forEach((row) => {
      let curX = 0;
      row.forEach((key) => {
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

        if (key.label) {
          const txt = document.createElementNS("http://www.w3.org/2000/svg", "text");
          txt.setAttribute("x", key.w / 2);
          txt.setAttribute("y", key.shift ? keyH - 8 : keyH / 2 + 5);
          txt.setAttribute("text-anchor", "middle");
          if (key.label.length > 2) txt.setAttribute("font-size", "10");
          txt.textContent = key.label;
          g.appendChild(txt);
        }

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
    // Auth & Mobile Viewport listeners
    if (this.btnLogout) {
      this.btnLogout.addEventListener("click", () => this.logout());
    }
    if (this.accountAvatar) {
      this.accountAvatar.addEventListener("error", () => {
        this.accountAvatar.classList.add("hidden");
        this.accountInitials.classList.remove("hidden");
      });
    }
    if (this.explorerBackdrop) {
      this.explorerBackdrop.addEventListener("click", () => this.toggleExplorer(false));
    }
    if (this.mobileQuery && typeof this.mobileQuery.addEventListener === "function") {
      this.mobileQuery.addEventListener("change", () => this.applyViewportMode(true));
    }

    // VS Code Explorer Sidebar toggle (Button + Cmd+B / Ctrl+B)
    this.btnToggleExplorer.addEventListener("click", () => this.toggleExplorer());
    this.btnCloseExplorer.addEventListener("click", () => this.toggleExplorer(false));

    this.btnNewFolder.addEventListener("click", () => {
      this.newFolderForm.classList.toggle("hidden");
      if (!this.newFolderForm.classList.contains("hidden")) {
        this.newFolderInput.focus();
      }
    });

    this.newFolderForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      const name = this.newFolderInput.value.trim();
      if (!name) return;
      await this.createFolder(name);
      this.newFolderInput.value = "";
      this.newFolderForm.classList.add("hidden");
    });

    // Modals (Lightbox + Output File Viewer)
    this.btnCloseLightbox.addEventListener("click", () => this.closeImageLightbox());
    this.imageLightboxModal.addEventListener("click", (e) => {
      if (e.target === this.imageLightboxModal) this.closeImageLightbox();
    });
    this.lightboxClaimForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      await this.claimActiveLightboxImage();
    });

    this.btnCloseOutputViewer.addEventListener("click", () => this.closeOutputViewer());
    this.outputViewerModal.addEventListener("click", (e) => {
      if (e.target === this.outputViewerModal) this.closeOutputViewer();
    });
    this.btnCopyOutput.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(this.outputFileContent.textContent || "");
        this.btnCopyOutput.textContent = "Copied!";
        this.showToast("Markdown copied to clipboard", "success");
        setTimeout(() => { this.btnCopyOutput.textContent = "Copy Markdown"; }, 1200);
      } catch (_) {}
    });
    if (this.btnCloseInfoModal) {
      this.btnCloseInfoModal.addEventListener("click", () => this.closeInfoModal());
    }
    if (this.infoModal) {
      this.infoModal.addEventListener("click", (e) => {
        if (e.target === this.infoModal) this.closeInfoModal();
      });
    }
    this.btnOpenQuestFromOutput.addEventListener("click", async () => {
      const targetID = this.activeOutputBookmarkId;
      this.closeOutputViewer();
      if (targetID) {
        await this.openBookmark(targetID, { switchToPractice: true, shouldFocus: true });
      }
    });

    // Mode switching
    this.tabPractice.addEventListener("click", () => this.switchMode("practice"));
    this.tabBookmarks.addEventListener("click", () => this.switchMode("bookmarks"));

    // Practice Source Switcher (Keybr Letter Drills vs Prefilled Website Bookmark)
    if (this.btnSourceKeybr) {
      this.btnSourceKeybr.addEventListener("click", () => this.setPracticeSource("keybr"));
    }
    if (this.btnSourceBookmark) {
      this.btnSourceBookmark.addEventListener("click", () => this.setPracticeSource("bookmark"));
    }
    if (this.btnSwitchBookmark) {
      this.btnSwitchBookmark.addEventListener("click", () => this.switchMode("bookmarks"));
    }

    // Bookmark ingestion (Add & Start vs Add to Queue)
    this.bookmarkForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      const url = this.bookmarkUrlInput.value.trim();
      if (!url) return;
      await this.scrapeBookmark(url, { queueOnly: false, folder: this.bookmarkFolderSelect.value });
    });

    this.bookmarkQueueBtn.addEventListener("click", async () => {
      const url = this.bookmarkUrlInput.value.trim();
      if (!url) {
        this.bookmarkUrlInput.focus();
        return;
      }
      await this.scrapeBookmark(url, { queueOnly: true, folder: this.bookmarkFolderSelect.value });
    });

    this.bookmarkExampleBtn.addEventListener("click", async () => {
      this.bookmarkUrlInput.value = EXAMPLE_URL;
      await this.scrapeBookmark(EXAMPLE_URL, { queueOnly: false, folder: this.bookmarkFolderSelect.value });
    });

    this.bookmarkExampleXBtn.addEventListener("click", async () => {
      this.bookmarkUrlInput.value = EXAMPLE_X_URL;
      await this.scrapeBookmark(EXAMPLE_X_URL, { queueOnly: false, folder: this.bookmarkFolderSelect.value });
    });

    this.bookmarkExamplePdfBtn.addEventListener("click", async () => {
      this.bookmarkUrlInput.value = EXAMPLE_PDF_URL;
      await this.scrapeBookmark(EXAMPLE_PDF_URL, { queueOnly: false, folder: this.bookmarkFolderSelect.value });
    });

    // Bookmark Library filters & collapse toggle
    this.bookmarkFilters.addEventListener("click", (e) => {
      const btn = e.target.closest(".filter-chip");
      if (!btn) return;
      this.bookmarkFilter = btn.getAttribute("data-filter") || "all";
      this.bookmarkFilters.querySelectorAll(".filter-chip").forEach((chip) => {
        chip.classList.toggle("active", chip === btn);
      });
      this.renderBookmarkList();
    });

    this.btnToggleLibrary.addEventListener("click", () => {
      this.libraryCollapsed = !this.libraryCollapsed;
      this.writePref("kaiboard.libraryCollapsed", this.libraryCollapsed ? "1" : "0");
      this.applyLibraryCollapsedState();
    });

    this.btnPrevCheckpoint.addEventListener("click", () => {
      if (!this.activeBookmark) return;
      const prev = this.activeBookmark.activeCheckpoint - 1;
      if (prev >= 0) this.selectCheckpoint(prev);
    });

    this.btnNextCheckpoint.addEventListener("click", () => {
      if (!this.activeBookmark) return;
      const next = this.activeBookmark.activeCheckpoint + 1;
      if (next < this.activeBookmark.checkpoints.length) this.selectCheckpoint(next);
    });

    this.btnBannerNext.addEventListener("click", () => {
      this.checkpointBanner.classList.add("hidden");
      if (this.activeBookmark) {
        this.loadActiveCheckpointIntoBuffer();
        this.focusInput();
      }
    });

    // Focus handling & Global Shortcuts (Cmd+B / Ctrl+B Explorer, Escape Modals)
    this.typingSection.addEventListener("click", () => this.focusInput());
    this.focusOverlay.addEventListener("click", () => this.focusInput());
    window.addEventListener("keydown", (e) => {
      if (e.key === "Escape" && this.isAnyModalOpen()) {
        e.preventDefault();
        this.closeImageLightbox();
        this.closeOutputViewer();
        this.closeInfoModal();
        return;
      }
      if (!this.authenticated) return;
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "b") {
        e.preventDefault();
        this.toggleExplorer();
        return;
      }
      if (this.isMobile || this.isAnyModalOpen()) return;

      const activeTag = document.activeElement ? document.activeElement.tagName : "";
      if (activeTag === "INPUT" || activeTag === "SELECT" || activeTag === "BUTTON") {
        return;
      }
      if (document.activeElement !== this.hiddenInput && !e.metaKey && !e.ctrlKey) {
        this.focusInput();
      }
    });

    this.hiddenInput.addEventListener("blur", () => {
      if (this.isMobile || !this.authenticated || this.isAnyModalOpen()) return;
      const activeTag = document.activeElement ? document.activeElement.tagName : "";
      // Don't dim the typing area while user is interacting with bookmark form/sidebar
      if (activeTag === "INPUT" || activeTag === "BUTTON" || activeTag === "SELECT") {
        return;
      }
      if (this.lessonText) {
        this.focusOverlay.classList.remove("hidden");
      }
    });

    this.hiddenInput.addEventListener("focus", () => {
      this.focusOverlay.classList.add("hidden");
    });

    this.hiddenInput.addEventListener("keydown", (e) => this.handleKeyDown(e));

    // Toolbar buttons
    document.getElementById("btnReset").addEventListener("click", () => this.resetCurrentTyping());
    document.getElementById("btnSkip").addEventListener("click", () => {
      if (this.isBookmarkPractice()) {
        const next = (this.activeBookmark.activeCheckpoint + 1) % this.activeBookmark.checkpoints.length;
        this.selectCheckpoint(next);
      } else {
        this.loadNewLesson();
      }
    });

    document.getElementById("btnToggleKeyboard").addEventListener("click", () => {
      this.keyboardSection.classList.toggle("hidden-kb");
    });

    const soundBtn = document.getElementById("soundToggle");
    const soundIcon = document.getElementById("soundIcon");
    soundBtn.addEventListener("click", () => {
      this.sound.enabled = !this.sound.enabled;
      soundIcon.textContent = this.sound.enabled ? "🔊" : "🔇";
      this.writePref("kaiboard.sound", this.sound.enabled ? "on" : "off");
    });

    const themeBtn = document.getElementById("themeToggle");
    themeBtn.addEventListener("click", () => {
      const current = document.documentElement.getAttribute("data-theme") || "light";
      const next = current === "light" ? "dark" : "light";
      document.documentElement.setAttribute("data-theme", next);
      this.writePref("kaiboard.theme", next);
    });

    document.getElementById("btnSettings").addEventListener("click", () => {
      const currentTheme = document.documentElement.getAttribute("data-theme") || "light";
      const kbVisible = !this.keyboardSection.classList.contains("hidden-kb");
      this.openInfoModal(
        "⚙️",
        "Workspace Settings & Shortcuts",
        `
          <div class="info-kv-list">
            <div class="info-kv-row"><span>Theme</span><strong>${currentTheme === "dark" ? "Dark Mode" : "Light Mode"}</strong></div>
            <div class="info-kv-row"><span>Mechanical Key Audio</span><strong>${this.sound.enabled ? "Enabled" : "Muted"}</strong></div>
            <div class="info-kv-row"><span>Virtual Keyboard</span><strong>${kbVisible ? "Visible" : "Hidden"}</strong></div>
            <div class="info-kv-row"><span>Toggle File Explorer</span><kbd>⌘B / Ctrl+B</kbd></div>
            <div class="info-kv-row"><span>Reset Current Lesson</span><kbd>Ctrl + ←</kbd></div>
            <div class="info-kv-row"><span>Next Lesson / Checkpoint</span><kbd>Ctrl + →</kbd></div>
          </div>
        `
      );
    });

    document.getElementById("btnTour").addEventListener("click", () => {
      this.openInfoModal(
        "⌨️",
        "How Kaiboard Works",
        `
          <p class="info-paragraph"><strong>Practice Mode</strong> builds touch-typing speed key-by-key, unlocking letters as you calibrate accuracy and speed.</p>
          <p class="info-paragraph"><strong>Bookmarks Mode</strong> turns web articles, X posts, and PDFs into subtitle checkpoints with inline Rabbit Hole links and inspectable Visual Artifacts.</p>
          <p class="info-paragraph"><strong>File Explorer (⌘B / Ctrl+B)</strong> organizes bookmarks into folders and lets you read or copy their generated Markdown notes.</p>
        `
      );
    });
  }

  syncWorkspaceVisibility() {
    const inBookmarks = this.mode === "bookmarks" || this.isMobile;
    const inBookmarkPractice = !inBookmarks && this.practiceSource === "bookmark" && Boolean(this.activeBookmark);

    this.tabPractice.classList.toggle("active", !inBookmarks);
    this.tabBookmarks.classList.toggle("active", inBookmarks);

    if (this.bookmarksView) {
      this.bookmarksView.classList.toggle("hidden", !inBookmarks);
    }
    if (this.practiceWorkspace) {
      this.practiceWorkspace.classList.toggle("hidden", inBookmarks);
      this.practiceWorkspace.classList.toggle("with-gadgets", inBookmarkPractice);
    }

    // Practice Source Switcher appears when user has saved bookmarks
    if (this.practiceSourceBar) {
      const hasBookmarks = (this.bookmarks && this.bookmarks.length > 0) || Boolean(this.activeBookmark);
      this.practiceSourceBar.classList.toggle("hidden", inBookmarks || !hasBookmarks);
      if (this.btnSourceKeybr) {
        this.btnSourceKeybr.classList.toggle("active", !inBookmarkPractice);
        this.btnSourceKeybr.setAttribute("aria-selected", String(!inBookmarkPractice));
      }
      if (this.btnSourceBookmark) {
        this.btnSourceBookmark.classList.toggle("active", inBookmarkPractice);
        this.btnSourceBookmark.setAttribute("aria-selected", String(inBookmarkPractice));
      }
      if (this.sourceBookmarkLabel) {
        const bmTitle = this.activeBookmark
          ? this.activeBookmark.title
          : (this.bookmarks && this.bookmarks[0] ? this.bookmarks[0].title : "Bookmark Content");
        this.sourceBookmarkLabel.textContent = `Website: ${bmTitle}`;
      }
      if (this.practiceSourceHost) {
        const host = this.activeBookmark && this.activeBookmark.host ? this.activeBookmark.host : "";
        this.practiceSourceHost.textContent = host;
        this.practiceSourceHost.title = this.activeBookmark ? this.activeBookmark.url : "";
        this.practiceSourceHost.classList.toggle("hidden", !inBookmarkPractice || !host);
      }
    }

    // Keybr-only progression rows vs Bookmark Quest HUD + Right-Side Gadgets Rail
    this.practiceOnlyRowKeys.classList.toggle("hidden", inBookmarkPractice);
    this.practiceOnlyRowCurrent.classList.toggle("hidden", inBookmarkPractice);
    this.questHud.classList.toggle("hidden", !inBookmarkPractice);
    if (this.gadgetsRail) {
      this.gadgetsRail.classList.toggle("hidden", !inBookmarkPractice);
    }
    this.typingSection.classList.toggle("formatted-doc-section", inBookmarkPractice);
    if (this.docBufferHeader) {
      this.docBufferHeader.classList.toggle("hidden", !inBookmarkPractice);
    }
    this.textBuffer.classList.toggle("doc-formatted", inBookmarkPractice);
  }

  async setPracticeSource(source, opts = { persist: true }) {
    if (this.isMobile) return;
    if (source === "bookmark") {
      if (!this.activeBookmark) {
        await this.refreshBookmarks({ loadActive: true });
      }
      if (!this.activeBookmark) {
        await this.switchMode("bookmarks");
        return;
      }
      this.practiceSource = "bookmark";
      if (opts.persist !== false) {
        this.writePref("kaiboard.practiceSource", "bookmark");
      }
      this.mode = "practice";
      if (opts.persist !== false) {
        this.writePref("kaiboard.mode", "practice");
      }
      this.syncWorkspaceVisibility();
      this.renderQuestHud();
      this.loadActiveCheckpointIntoBuffer();
      this.focusInput();
      return;
    }

    this.practiceSource = "keybr";
    if (opts.persist !== false) {
      this.writePref("kaiboard.practiceSource", "keybr");
    }
    this.mode = "practice";
    if (opts.persist !== false) {
      this.writePref("kaiboard.mode", "practice");
    }
    this.checkpointBanner.classList.add("hidden");
    this.syncWorkspaceVisibility();
    await this.loadNewLesson();
    this.focusInput();
  }

  async switchMode(mode, opts = { persist: true }) {
    if (this.isMobile && mode !== "bookmarks") {
      mode = "bookmarks";
    }
    this.mode = mode;
    if (opts.persist !== false && !this.isMobile) {
      this.writePref("kaiboard.mode", mode);
    }

    if (mode === "bookmarks") {
      this.hiddenInput.blur();
      this.focusOverlay.classList.add("hidden");
      this.syncWorkspaceVisibility();
      await this.refreshBookmarks({ loadActive: false });
      return;
    }

    // Practice mode: either prefilled website bookmark OR Keybr letter drills
    if (this.practiceSource === "bookmark") {
      if (!this.activeBookmark) {
        await this.refreshBookmarks({ loadActive: true });
      }
      if (this.activeBookmark) {
        this.syncWorkspaceVisibility();
        this.renderQuestHud();
        this.loadActiveCheckpointIntoBuffer();
        this.focusInput();
        return;
      }
      this.practiceSource = "keybr";
    }

    this.checkpointBanner.classList.add("hidden");
    this.syncWorkspaceVisibility();
    await this.loadNewLesson();
    this.focusInput();
  }

  focusInput() {
    if (this.isMobile || !this.authenticated || this.mode !== "practice") return;
    this.sound.init();
    this.hiddenInput.focus({ preventScroll: true });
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
      this.sse.addEventListener("checkpoint:completed", (e) => {
        const payload = JSON.parse(e.data);
        if (payload.state) this.updateStateView(payload.state);
      });
      this.sse.addEventListener("rabbithole:discovered", (e) => {
        const payload = JSON.parse(e.data);
        if (payload.state) this.updateStateView(payload.state);
      });
      this.sse.addEventListener("bookmark:created", (e) => {
        const payload = JSON.parse(e.data);
        if (payload.fileTree) {
          this.fileTree = payload.fileTree;
          this.renderExplorerTree();
        }
        if (payload.state) {
          this.bookmarks = payload.state.bookmarks || this.bookmarks;
          this.updateStateView(payload.state);
          if (this.mode === "bookmarks") this.renderBookmarkList();
        }
      });
      this.sse.addEventListener("bookmark:deleted", (e) => {
        const payload = JSON.parse(e.data);
        if (payload.state) {
          this.bookmarks = payload.state.bookmarks || [];
          this.updateStateView(payload.state);
          if (this.mode === "bookmarks") this.renderBookmarkList();
        }
        this.refreshFileTree();
      });
      this.sse.addEventListener("folder:updated", (e) => {
        const payload = JSON.parse(e.data);
        if (payload.folders) {
          this.folders = payload.folders;
          this.renderFolderSelectors();
        }
        if (payload.fileTree) {
          this.fileTree = payload.fileTree;
          this.renderExplorerTree();
        }
        if (payload.state) {
          this.bookmarks = payload.state.bookmarks || this.bookmarks;
          this.updateStateView(payload.state);
          if (this.mode === "bookmarks") this.renderBookmarkList();
        }
      });
      this.sse.addEventListener("bookmark:updated", (e) => {
        const payload = JSON.parse(e.data);
        if (payload.fileTree) {
          this.fileTree = payload.fileTree;
          this.renderExplorerTree();
        }
        if (payload.state) {
          this.bookmarks = payload.state.bookmarks || this.bookmarks;
          this.updateStateView(payload.state);
          if (this.mode === "bookmarks") this.renderBookmarkList();
        }
      });
      this.sse.addEventListener("image:inspected", (e) => {
        const payload = JSON.parse(e.data);
        if (payload.fileTree) {
          this.fileTree = payload.fileTree;
          this.renderExplorerTree();
        }
        if (payload.state) this.updateStateView(payload.state);
      });
    } catch (err) {
      console.warn("SSE connection error:", err);
    }
  }

  async fetchState() {
    try {
      const res = await fetch("/api/state");
      if (res.status === 401 && this.authEnabled) {
        this.showAuthGate("Your session expired. Please sign in again.");
        return;
      }
      if (res.ok) {
        const state = await res.json();
        this.updateStateView(state);
      }
    } catch (err) {
      console.error("Failed to fetch state:", err);
    }
  }

  // ==================== VS CODE FILE EXPLORER & FOLDERS ====================

  async refreshFileTree() {
    try {
      const res = await fetch("/api/folders");
      if (!res.ok) return;
      const data = await res.json();
      if (Array.isArray(data.folders)) {
        this.folders = data.folders;
        this.renderFolderSelectors();
      }
      if (Array.isArray(data.fileTree)) {
        this.fileTree = data.fileTree;
        this.renderExplorerTree();
      }
    } catch (err) {
      console.error("Failed to refresh file tree:", err);
    }
  }

  renderFolderSelectors() {
    const folders = this.folders && this.folders.length > 0 ? this.folders : ["Inbox"];
    const current = this.bookmarkFolderSelect.value || "Inbox";
    this.bookmarkFolderSelect.innerHTML = folders
      .map((f) => `<option value="${this.escapeAttr(f)}">${this.escapeHTML(f)}</option>`)
      .join("");
    if (folders.includes(current)) {
      this.bookmarkFolderSelect.value = current;
    }
  }

  sourceIcon(sourceType) {
    if (sourceType === "x") return "𝕏";
    if (sourceType === "pdf") return "📑";
    return "🌐";
  }

  renderExplorerTree() {
    this.explorerTree.innerHTML = "";
    const tree = this.fileTree || [];
    if (tree.length === 0) {
      this.explorerTree.innerHTML = `<div class="tree-empty-folder">No folders yet.</div>`;
      return;
    }

    tree.forEach((folderNode) => {
      const group = document.createElement("div");
      group.className = "tree-folder-group";
      group.setAttribute("data-testid", "explorer-folder");
      group.setAttribute("data-folder-name", folderNode.name);

      const isCollapsed = this.collapsedFolders.has(folderNode.name);

      const row = document.createElement("div");
      row.className = "tree-folder-row";

      const folderBtn = document.createElement("button");
      folderBtn.type = "button";
      folderBtn.className = "tree-folder-btn";
      folderBtn.setAttribute("data-testid", `explorer-folder-toggle-${folderNode.name}`);
      folderBtn.innerHTML = `
        <span>${isCollapsed ? "▸" : "▾"}</span>
        <span>📁</span>
        <span>${this.escapeHTML(folderNode.name)}</span>
        <span class="tree-folder-count">${(folderNode.files || []).length}</span>
      `;
      folderBtn.addEventListener("click", () => {
        if (this.collapsedFolders.has(folderNode.name)) {
          this.collapsedFolders.delete(folderNode.name);
        } else {
          this.collapsedFolders.add(folderNode.name);
        }
        this.renderExplorerTree();
      });
      row.appendChild(folderBtn);

      if (folderNode.name !== "Inbox") {
        const delBtn = document.createElement("button");
        delBtn.type = "button";
        delBtn.className = "bookmark-card-delete";
        delBtn.title = `Delete folder "${folderNode.name}"`;
        delBtn.textContent = "×";
        delBtn.addEventListener("click", (e) => {
          e.stopPropagation();
          this.deleteFolder(folderNode.name);
        });
        row.appendChild(delBtn);
      }

      group.appendChild(row);

      if (!isCollapsed) {
        const filesWrap = document.createElement("div");
        filesWrap.className = "tree-folder-files";
        const files = folderNode.files || [];
        if (files.length === 0) {
          filesWrap.innerHTML = `<span class="tree-empty-folder">(empty)</span>`;
        } else {
          files.forEach((f) => {
            const fileBtn = document.createElement("button");
            fileBtn.type = "button";
            const isActive = this.activeBookmark && this.activeBookmark.id === f.bookmarkId;
            fileBtn.className = `tree-file-btn${isActive ? " active" : ""}`;
            fileBtn.setAttribute("data-testid", "explorer-file");
            fileBtn.setAttribute("data-bookmark-id", f.bookmarkId);
            fileBtn.title = `View written output: ${f.path}`;
            fileBtn.innerHTML = `
              <span>${this.sourceIcon(f.sourceType)}</span>
              <span class="tree-file-name">${this.escapeHTML(f.name)}</span>
              <span class="tree-file-pct">${f.progressPercent}%</span>
            `;
            fileBtn.addEventListener("click", () => this.openOutputViewer(f.bookmarkId));
            filesWrap.appendChild(fileBtn);
          });
        }
        group.appendChild(filesWrap);
      }

      this.explorerTree.appendChild(group);
    });
  }

  async createFolder(name) {
    try {
      const res = await fetch("/api/folders", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name }),
      });
      if (!res.ok) return;
      const data = await res.json();
      if (data.folders) {
        this.folders = data.folders;
        this.renderFolderSelectors();
        this.bookmarkFolderSelect.value = data.name || name;
      }
      if (data.fileTree) {
        this.fileTree = data.fileTree;
        this.renderExplorerTree();
      }
      if (this.mode === "bookmarks") this.renderBookmarkList();
    } catch (err) {
      console.error("Failed to create folder:", err);
    }
  }

  async deleteFolder(name) {
    try {
      const res = await fetch(`/api/folders/${encodeURIComponent(name)}`, { method: "DELETE" });
      if (!res.ok) return;
      const data = await res.json();
      if (data.folders) {
        this.folders = data.folders;
        this.renderFolderSelectors();
      }
      if (data.fileTree) {
        this.fileTree = data.fileTree;
        this.renderExplorerTree();
      }
      if (data.state) {
        this.bookmarks = data.state.bookmarks || this.bookmarks;
        this.updateStateView(data.state);
        if (this.mode === "bookmarks") this.renderBookmarkList();
      }
    } catch (err) {
      console.error("Failed to delete folder:", err);
    }
  }

  async moveBookmarkFolder(bookmarkID, folder) {
    try {
      const res = await fetch(`/api/bookmarks/${encodeURIComponent(bookmarkID)}/folder`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ folder }),
      });
      if (!res.ok) return;
      const data = await res.json();
      if (data.state) {
        this.bookmarks = data.state.bookmarks || this.bookmarks;
        this.updateStateView(data.state);
      }
      if (data.bookmark && this.activeBookmark && this.activeBookmark.id === data.bookmark.id) {
        this.activeBookmark = data.bookmark;
        if (this.isBookmarkPractice()) this.renderEasterEggsGadget();
      }
      if (data.fileTree) {
        this.fileTree = data.fileTree;
        this.renderExplorerTree();
      }
      this.renderBookmarkList();
    } catch (err) {
      console.error("Failed to move bookmark:", err);
    }
  }

  async updateBookmarkTags(bookmarkID, opts = {}) {
    try {
      const res = await fetch(`/api/bookmarks/${encodeURIComponent(bookmarkID)}/tags`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(opts),
      });
      if (!res.ok) return;
      const data = await res.json();
      if (data.state) {
        this.bookmarks = data.state.bookmarks || this.bookmarks;
        this.updateStateView(data.state);
      }
      if (data.bookmark && this.activeBookmark && this.activeBookmark.id === data.bookmark.id) {
        this.activeBookmark = data.bookmark;
        if (this.isBookmarkPractice()) this.renderEasterEggsGadget();
      }
      if (data.fileTree) {
        this.fileTree = data.fileTree;
        this.renderExplorerTree();
      }
      this.renderBookmarkList();
    } catch (err) {
      console.error("Failed to update tags:", err);
    }
  }

  async openOutputViewer(bookmarkID) {
    try {
      const res = await fetch(`/api/bookmarks/${encodeURIComponent(bookmarkID)}/output`);
      if (!res.ok) return;
      const data = await res.json();
      if (this.isMobile && this.explorerOpen) {
        this.toggleExplorer(false);
      }
      this.activeOutputBookmarkId = bookmarkID;
      this.outputFilePath.textContent = data.path;
      this.outputFileContent.textContent = data.content;
      this.outputViewerModal.classList.remove("hidden");
    } catch (err) {
      console.error("Failed to open output file:", err);
    }
  }

  closeOutputViewer() {
    this.outputViewerModal.classList.add("hidden");
    this.activeOutputBookmarkId = null;
  }

  // ==================== VISUAL ARTIFACTS (IMAGE GAMEOLOGY) ====================

  renderImageArtifactsDeck(cp) {
    const imgs = (cp && cp.images) ? cp.images : [];
    if (!this.isBookmarkPractice() || imgs.length === 0) {
      this.imageArtifactsDeck.classList.add("hidden");
      this.imageArtifactsGrid.innerHTML = "";
      return;
    }

    this.imageArtifactsDeck.classList.remove("hidden");
    const inspectedCount = imgs.filter((im) => im.inspected).length;
    this.imageArtifactsSummary.textContent = `${inspectedCount} / ${imgs.length}`;

    this.imageArtifactsGrid.innerHTML = "";
    imgs.forEach((im) => {
      const card = document.createElement("div");
      card.className = `image-artifact-card${im.inspected ? " inspected" : ""}`;
      card.setAttribute("data-testid", "image-artifact-card");
      card.setAttribute("data-image-id", im.id);

      const badgeText = im.inspected ? "Collected ✓" : "Uninspected Relic";
      const btnText = im.inspected ? "View Artifact ✓" : "Inspect & Claim (+25 XP)";

      card.innerHTML = `
        <div class="artifact-thumb-wrap" title="Click to inspect full image">
          <img src="${this.escapeAttr(im.url)}" alt="${this.escapeAttr(im.alt)}" loading="lazy" />
          <span class="artifact-badge" data-testid="image-artifact-status">${badgeText}</span>
        </div>
        <div class="artifact-meta">
          <div class="artifact-alt" title="${this.escapeAttr(im.alt)}">${this.escapeHTML(im.alt)}</div>
          ${im.note ? `<div class="artifact-note-preview">"${this.escapeHTML(im.note)}"</div>` : ""}
        </div>
        <button type="button" class="btn-inspect-image" data-testid="btn-inspect-image">${btnText}</button>
      `;

      const openFn = () => this.openImageLightbox(im);
      card.querySelector(".artifact-thumb-wrap").addEventListener("click", openFn);
      card.querySelector(".btn-inspect-image").addEventListener("click", openFn);

      this.imageArtifactsGrid.appendChild(card);
    });
  }

  openImageLightbox(img) {
    this.activeLightboxImage = img;
    this.lightboxTitle.textContent = img.alt || "Visual Artifact";
    this.lightboxImage.src = img.url;
    this.lightboxImage.alt = img.alt || "";
    this.lightboxCaption.textContent = img.caption || img.url;
    this.imageNoteInput.value = img.note || "";
    this.btnClaimImage.textContent = img.inspected
      ? "✓ Save Observation Note"
      : "✓ Inspect & Claim Artifact (+25 XP)";
    this.imageLightboxModal.classList.remove("hidden");
    this.imageNoteInput.focus();
  }

  closeImageLightbox() {
    this.imageLightboxModal.classList.add("hidden");
    this.activeLightboxImage = null;
  }

  async claimActiveLightboxImage() {
    if (!this.activeBookmark || !this.activeLightboxImage) return;
    const imgID = this.activeLightboxImage.id;
    const note = this.imageNoteInput.value.trim();

    try {
      const res = await fetch(`/api/bookmarks/${encodeURIComponent(this.activeBookmark.id)}/image/inspect`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          checkpointIndex: this.activeBookmark.activeCheckpoint,
          imageId: imgID,
          note,
        }),
      });
      if (!res.ok) return;
      const data = await res.json();
      if (data.newlyInspected) {
        this.sound.playDiscoveryChime();
      }
      if (data.bookmark) {
        this.activeBookmark = data.bookmark;
      }
      if (data.state) {
        this.bookmarks = data.state.bookmarks || this.bookmarks;
        this.updateStateView(data.state);
      }
      if (data.fileTree) {
        this.fileTree = data.fileTree;
        this.renderExplorerTree();
      }
      this.renderBookmarkList();
      this.renderQuestHud();
      this.closeImageLightbox();
    } catch (err) {
      console.error("Failed to inspect image artifact:", err);
    }
  }

  // ==================== BOOKMARKS, CHECKPOINTS & RABBIT HOLES ====================

  async refreshBookmarks(opts = { loadActive: false }) {
    try {
      const res = await fetch("/api/bookmarks");
      if (res.status === 401 && this.authEnabled) {
        this.showAuthGate("Your session expired. Please sign in again.");
        return;
      }
      if (!res.ok) return;
      const data = await res.json();
      this.bookmarks = data.bookmarks || [];
      if (Array.isArray(data.folders)) {
        this.folders = data.folders;
        this.renderFolderSelectors();
      }
      if (Array.isArray(data.fileTree)) {
        this.fileTree = data.fileTree;
        this.renderExplorerTree();
      }
      if (data.gamelogy) this.renderGamelogyHud(data.gamelogy);

      this.renderBookmarkList();

      if (this.isMobile) {
        return;
      }

      const targetId = (this.activeBookmark && this.bookmarks.some((b) => b.id === this.activeBookmark.id))
        ? this.activeBookmark.id
        : data.activeBookmarkId || (this.bookmarks[0] ? this.bookmarks[0].id : "");

      if (opts.loadActive && targetId) {
        await this.openBookmark(targetId, { switchToPractice: false, shouldFocus: false });
      } else if (!targetId) {
        this.activeBookmark = null;
        this.breadcrumbs = [];
        this.syncWorkspaceVisibility();
      } else {
        // Keep activeBookmark reference synced in background
        const matched = this.bookmarks.find((b) => b.id === targetId);
        if (matched && (!this.activeBookmark || this.activeBookmark.id === targetId)) {
          this.activeBookmark = matched;
        }
        this.syncWorkspaceVisibility();
      }
    } catch (err) {
      console.error("Failed to fetch bookmarks:", err);
    }
  }

  async scrapeBookmark(url, opts = {}) {
    const queueOnly = this.isMobile ? true : Boolean(opts.queueOnly);
    this.setBookmarkStatus(
      this.isMobile
        ? "Saving bookmark link to your library..."
        : "Scraping source, building subtitle checkpoints, images & rabbit holes...",
      false
    );
    this.bookmarkScrapeBtn.disabled = true;
    this.bookmarkQueueBtn.disabled = true;

    try {
      const res = await fetch("/api/bookmarks", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          url,
          parentId: opts.parentId || "",
          parentLabel: opts.parentLabel || "",
          rabbitHoleId: opts.rabbitHoleId || "",
          folder: opts.folder || "",
          queueOnly,
        }),
      });

      if (res.status === 401 && this.authEnabled) {
        this.showAuthGate("Your session expired. Please sign in again.");
        return;
      }

      const data = await res.json();
      if (!res.ok) {
        this.setBookmarkStatus(data.error || "Failed to scrape URL.", true);
        return;
      }

      const scrapedBM = data.bookmark;
      if (data.state) {
        this.bookmarks = data.state.bookmarks || [];
        this.updateStateView(data.state);
      }
      if (data.fileTree) {
        this.fileTree = data.fileTree;
        this.renderExplorerTree();
      }

      this.bookmarkUrlInput.value = "";

      if (this.isMobile) {
        this.setBookmarkStatus(
          `Saved to "${scrapedBM.folder}": "${scrapedBM.title}" [${scrapedBM.sourceType}] — ready for desktop typing`,
          false
        );
        this.showToast(`Saved "${scrapedBM.title}" to ${scrapedBM.folder}`, "success");
        this.renderBookmarkList();
        return;
      }

      if (queueOnly) {
        if (!this.activeBookmark) {
          this.activeBookmark = scrapedBM;
        }
        this.setBookmarkStatus(
          `Added to "${scrapedBM.folder}": "${scrapedBM.title}" [${scrapedBM.sourceType}] — ${scrapedBM.checkpoints.length} checkpoints, ${scrapedBM.totalImages || 0} images`,
          false
        );
        this.renderBookmarkList();
        this.syncWorkspaceVisibility();
        return;
      }

      this.activeBookmark = scrapedBM;
      this.breadcrumbs = data.breadcrumbs || [];
      this.checkpointBanner.classList.add("hidden");
      const diveSuffix = opts.parentId ? ` (Dived to Depth ${this.activeBookmark.depth}, +50 Explorer XP!)` : "";
      this.setBookmarkStatus(
        `Quest ready [${this.activeBookmark.sourceType}]: "${this.activeBookmark.title}" — ${this.activeBookmark.checkpoints.length} checkpoints, ${this.activeBookmark.totalImages || 0} images, ${this.activeBookmark.totalLinks} rabbit holes${diveSuffix}`,
        false
      );

      // Prefill Practice workspace with the scraped website content and switch to Practice tab
      this.mode = "practice";
      this.practiceSource = "bookmark";
      this.writePref("kaiboard.mode", "practice");
      this.writePref("kaiboard.practiceSource", "bookmark");
      this.renderBookmarkList();
      this.syncWorkspaceVisibility();
      this.renderQuestHud();
      this.loadActiveCheckpointIntoBuffer();
      this.focusInput();
    } catch (err) {
      this.setBookmarkStatus(`Scrape error: ${err.message}`, true);
    } finally {
      this.bookmarkScrapeBtn.disabled = false;
      this.bookmarkQueueBtn.disabled = false;
    }
  }

  async openBookmark(id, opts = { switchToPractice: true, shouldFocus: true }) {
    const switchToPractice = typeof opts === "boolean" ? true : opts.switchToPractice !== false;
    const shouldFocus = typeof opts === "boolean" ? opts : opts.shouldFocus !== false;
    try {
      const res = await fetch(`/api/bookmarks/${encodeURIComponent(id)}`);
      if (!res.ok) return;
      const data = await res.json();
      this.activeBookmark = data.bookmark;
      this.breadcrumbs = data.breadcrumbs || [];
      if (data.gamelogy) this.renderGamelogyHud(data.gamelogy);

      this.checkpointBanner.classList.add("hidden");
      if (switchToPractice && !this.isMobile) {
        this.mode = "practice";
        this.practiceSource = "bookmark";
        this.writePref("kaiboard.mode", "practice");
        this.writePref("kaiboard.practiceSource", "bookmark");
      }
      this.renderBookmarkList();
      this.syncWorkspaceVisibility();
      if (this.isBookmarkPractice()) {
        this.renderQuestHud();
        this.loadActiveCheckpointIntoBuffer();
        if (shouldFocus) this.focusInput();
      }
    } catch (err) {
      console.error("Failed to open bookmark:", err);
    }
  }

  async deleteBookmark(id) {
    try {
      const res = await fetch(`/api/bookmarks/${encodeURIComponent(id)}`, { method: "DELETE" });
      if (!res.ok) return;
      if (this.activeBookmark && this.activeBookmark.id === id) {
        this.activeBookmark = null;
      }
      await this.refreshBookmarks({ loadActive: this.mode === "practice" && this.practiceSource === "bookmark" });
    } catch (err) {
      console.error("Failed to delete bookmark:", err);
    }
  }

  async selectCheckpoint(index) {
    if (!this.activeBookmark) return;
    try {
      const res = await fetch(`/api/bookmarks/${encodeURIComponent(this.activeBookmark.id)}/checkpoint/select`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ index }),
      });
      if (!res.ok) return;
      const data = await res.json();
      this.activeBookmark = data.bookmark;
      this.breadcrumbs = data.breadcrumbs || this.breadcrumbs;
      this.bookmarks = this.bookmarks.map((b) => (b.id === this.activeBookmark.id ? this.activeBookmark : b));
      this.checkpointBanner.classList.add("hidden");
      this.renderBookmarkList();
      this.renderQuestHud();
      this.loadActiveCheckpointIntoBuffer();
      this.focusInput();
    } catch (err) {
      console.error("Failed to select checkpoint:", err);
    }
  }

  setBookmarkStatus(msg, isError = false) {
    this.bookmarkStatus.textContent = msg;
    this.bookmarkStatus.classList.toggle("error", isError);
  }

  updateBookmarksTabCount(count) {
    if (!this.tabBookmarksCount) return;
    this.tabBookmarksCount.textContent = String(count);
    this.tabBookmarksCount.classList.toggle("hidden", count === 0);
  }

  renderBookmarkList() {
    const all = this.bookmarks || [];
    this.updateBookmarksTabCount(all.length);

    // Aggregate library stats across all saved links
    let totalCPs = 0;
    let clearedCPs = 0;
    let totalStars = 0;
    let maxStars = 0;
    let totalLinks = 0;
    let discoveredLinks = 0;
    let completedBookmarks = 0;

    all.forEach((bm) => {
      const cpLen = (bm.checkpoints || []).length;
      const cleared = bm.completedCount || 0;
      totalCPs += cpLen;
      clearedCPs += cleared;
      totalStars += bm.totalStars || 0;
      maxStars += bm.maxStars || cpLen * 3;
      totalLinks += bm.totalLinks || 0;
      discoveredLinks += bm.discoveredLinks || 0;
      if (cpLen > 0 && cleared >= cpLen) completedBookmarks++;
    });

    const overallPct = totalCPs > 0 ? Math.round((clearedCPs / totalCPs) * 100) : 0;

    if (all.length === 0) {
      this.bookmarksOverview.textContent = "0 links saved";
      this.libraryOverallBar.classList.add("hidden");
    } else {
      this.bookmarksOverview.textContent = `${all.length} ${all.length === 1 ? "link" : "links"} · ${completedBookmarks}/${all.length} finished`;
      this.libraryOverallBar.classList.remove("hidden");
      this.libraryOverallFill.style.inlineSize = `${overallPct}%`;
      this.libraryOverallStats.textContent = `${clearedCPs}/${totalCPs} checkpoints (${overallPct}%) · ★ ${totalStars}/${maxStars} · 🐇 ${discoveredLinks}/${totalLinks} links`;
    }

    if (this.bookmarksKpiStrip) {
      this.bookmarksKpiStrip.innerHTML = `
        <span class="kpi-pill">📚 <strong>${all.length}</strong> Saved</span>
        <span class="kpi-pill">🔥 <strong>${clearedCPs} / ${totalCPs}</strong> Checkpoints</span>
        <span class="kpi-pill">★ <strong>${totalStars} / ${maxStars}</strong> Stars</span>
        <span class="kpi-pill">🐇 <strong>${discoveredLinks} / ${totalLinks}</strong> Rabbit Holes</span>
      `;
    }

    // Apply active filter (status, rabbit holes, or source tag web/x/pdf)
    const filtered = all.filter((bm) => {
      const cpLen = (bm.checkpoints || []).length;
      const cleared = bm.completedCount || 0;
      const isComplete = cpLen > 0 && cleared >= cpLen;
      const src = bm.sourceType || "web";
      if (this.bookmarkFilter.startsWith("source:")) {
        return src === this.bookmarkFilter.slice("source:".length);
      }
      switch (this.bookmarkFilter) {
        case "in_progress":
          return !isComplete;
        case "completed":
          return isComplete;
        case "rabbit_holes":
          return (bm.depth || 0) > 0;
        default:
          return true;
      }
    });

    this.bookmarkList.innerHTML = "";

    if (all.length === 0) {
      this.bookmarkList.innerHTML = `<div class="library-empty-state">Your bookmark library is empty. Paste any Web, X, or PDF URL above to start tracking your typing progress across links.</div>`;
      return;
    }

    if (filtered.length === 0) {
      this.bookmarkList.innerHTML = `<div class="library-empty-state">No bookmarks match this filter yet.</div>`;
      return;
    }

    const titleById = new Map(all.map((b) => [b.id, b.title]));
    const folderOptions = (this.folders && this.folders.length > 0 ? this.folders : ["Inbox"]);

    filtered.forEach((bm) => {
      const cpLen = (bm.checkpoints || []).length;
      const cleared = bm.completedCount || 0;
      const pct = typeof bm.progressPercent === "number"
        ? bm.progressPercent
        : (cpLen > 0 ? Math.round((cleared / cpLen) * 100) : 0);
      const isComplete = cpLen > 0 && cleared >= cpLen;
      const isInProgress = cleared > 0 && !isComplete;
      const isActive = Boolean(this.activeBookmark && this.activeBookmark.id === bm.id);
      const srcType = bm.sourceType || "web";
      const srcLabel = srcType === "x" ? "𝕏 x" : (srcType === "pdf" ? "📑 pdf" : "🌐 web");
      const uselessTag = bm.uselessTag || "vibe-certified";
      const customTags = (bm.tags || []).filter((t) => t !== srcType && t !== uselessTag);

      const statusLabel = isComplete ? "Completed 🏆" : (isInProgress ? "In Progress" : "Not Started");
      const statusCls = isComplete ? "completed" : (isInProgress ? "in-progress" : "");
      const depthLabel = bm.depth > 0 ? `Depth ${bm.depth}` : "Root";
      const parentTitle = bm.parentId ? (titleById.get(bm.parentId) || bm.parentLabel || "") : "";
      const actionLabel = isActive
        ? "Practice CP " + ((bm.activeCheckpoint || 0) + 1) + " →"
        : (isComplete ? "Replay in Practice →" : (cleared > 0 ? `Resume CP ${(bm.activeCheckpoint || 0) + 1} →` : "Practice →"));

      const card = document.createElement("article");
      card.className = `bookmark-card${isActive ? " active" : ""}${isComplete ? " completed" : ""}`;
      card.setAttribute("data-testid", "bookmark-card");
      card.setAttribute("data-bookmark-id", bm.id);
      card.setAttribute("data-source-type", srcType);

      const folderSelectOpts = folderOptions
        .map((f) => `<option value="${this.escapeAttr(f)}"${(bm.folder || "Inbox") === f ? " selected" : ""}>📁 ${this.escapeHTML(f)}</option>`)
        .join("");

      const customTagsHTML = customTags
        .map((t) => `<span class="tag-pill custom-tag" data-testid="custom-tag">#${this.escapeHTML(t)}<button type="button" class="btn-tag-action" data-remove-tag="${this.escapeAttr(t)}" title="Remove tag">×</button></span>`)
        .join("");

      card.innerHTML = `
        <div class="bookmark-card-top">
          <div class="bookmark-card-badges">
            <span class="bookmark-depth-tag">${this.escapeHTML(depthLabel)}</span>
            <span class="bookmark-status-pill ${statusCls}" data-testid="bookmark-card-status">${statusLabel}</span>
          </div>
          <div class="card-folder-row">
            <select class="card-folder-select" data-testid="bookmark-move-folder" title="Move bookmark to folder">${folderSelectOpts}</select>
            <button type="button" class="bookmark-card-delete" data-testid="bookmark-delete-btn" title="Remove bookmark">×</button>
          </div>
        </div>
        <div class="bookmark-card-body">
          <div class="bookmark-card-title" data-testid="bookmark-card-title" title="${this.escapeAttr(bm.title)}">${this.escapeHTML(bm.title)}</div>
          <a class="bookmark-card-url" href="${this.escapeAttr(bm.url)}" target="_blank" rel="noopener noreferrer" title="${this.escapeAttr(bm.url)}">${this.escapeHTML(bm.url)}</a>
          ${parentTitle ? `<div class="bookmark-card-lineage">↳ rabbit hole from ${this.escapeHTML(parentTitle)}</div>` : ""}
        </div>
        <div class="bookmark-tags-row" data-testid="bookmark-tags">
          <span class="tag-pill source-${this.escapeAttr(srcType)}" data-testid="source-tag">${srcLabel}</span>
          <span class="tag-pill useless-tag" data-testid="useless-tag" title="Auto-assigned useless tag">✨ ${this.escapeHTML(uselessTag)}<button type="button" class="btn-tag-action" data-testid="btn-reroll-useless" title="Re-roll useless tag">🎲</button></span>
          ${customTagsHTML}
        </div>
        <div class="card-progress-group">
          <div class="card-progress-row">
            <span data-testid="bookmark-card-checkpoints">${cleared} / ${cpLen} checkpoints</span>
            <span data-testid="bookmark-card-percent">${pct}%</span>
          </div>
          <div class="card-progress-track">
            <div class="card-progress-fill" style="inline-size: ${pct}%;"></div>
          </div>
        </div>
        <div class="bookmark-card-footer">
          <div class="bookmark-card-metrics">
            <span class="bookmark-card-stars" data-testid="bookmark-card-stars">★ ${bm.totalStars || 0}/${bm.maxStars || cpLen * 3}</span>
            ${(bm.totalImages || 0) > 0 ? `<span data-testid="bookmark-card-images">🖼️ ${bm.inspectedImages || 0}/${bm.totalImages}</span>` : ""}
            <span>🐇 ${bm.discoveredLinks || 0}/${bm.totalLinks || 0}</span>
            <span>${bm.totalWords || 0}w</span>
          </div>
          <div class="card-actions-group">
            <a class="btn-stage-nav mobile-open-link" href="${this.escapeAttr(bm.url)}" target="_blank" rel="noopener noreferrer" data-testid="bookmark-external-link">Open ↗</a>
            <button type="button" class="btn-stage-nav" data-testid="bookmark-view-output-btn" title="View written Markdown output file">📄</button>
            <button type="button" class="btn-card-open" data-testid="bookmark-open-btn">${actionLabel}</button>
          </div>
        </div>
      `;

      card.querySelector(".btn-card-open").addEventListener("click", () => {
        this.openBookmark(bm.id);
      });
      card.querySelector('[data-testid="bookmark-view-output-btn"]').addEventListener("click", () => {
        this.openOutputViewer(bm.id);
      });
      card.querySelector(".bookmark-card-delete").addEventListener("click", (e) => {
        e.stopPropagation();
        this.deleteBookmark(bm.id);
      });
      card.querySelector(".card-folder-select").addEventListener("change", (e) => {
        this.moveBookmarkFolder(bm.id, e.target.value);
      });
      card.querySelector('[data-testid="btn-reroll-useless"]').addEventListener("click", (e) => {
        e.stopPropagation();
        this.updateBookmarkTags(bm.id, { rerollUseless: true });
      });
      card.querySelectorAll("[data-remove-tag]").forEach((btn) => {
        btn.addEventListener("click", (e) => {
          e.stopPropagation();
          this.updateBookmarkTags(bm.id, { remove: btn.getAttribute("data-remove-tag") });
        });
      });

      this.bookmarkList.appendChild(card);
    });
  }

  renderQuestHud() {
    if (!this.activeBookmark) {
      this.questHud.classList.add("hidden");
      this.imageArtifactsDeck.classList.add("hidden");
      return;
    }
    this.questHud.classList.remove("hidden");

    // 1. Rabbit Hole Depth Breadcrumbs
    this.rabbitHoleBreadcrumbs.innerHTML = "";
    const crumbs = this.breadcrumbs.length > 0
      ? this.breadcrumbs
      : [{ id: this.activeBookmark.id, title: this.activeBookmark.title, depth: this.activeBookmark.depth }];

    crumbs.forEach((c, idx) => {
      if (idx > 0) {
        const sep = document.createElement("span");
        sep.className = "crumb-sep";
        sep.textContent = "→";
        this.rabbitHoleBreadcrumbs.appendChild(sep);
      }
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = `crumb-btn${c.id === this.activeBookmark.id ? " current" : ""}`;
      btn.setAttribute("data-testid", `crumb-depth-${c.depth}`);
      btn.textContent = `Depth ${c.depth}: ${c.title}`;
      btn.addEventListener("click", () => {
        if (c.id !== this.activeBookmark.id) this.openBookmark(c.id);
      });
      this.rabbitHoleBreadcrumbs.appendChild(btn);
    });

    // 2. Active Checkpoint Metadata
    const cps = this.activeBookmark.checkpoints || [];
    const activeIdx = this.activeBookmark.activeCheckpoint || 0;
    const cp = cps[activeIdx];
    if (!cp) return;

    this.checkpointStagePill.textContent = `Checkpoint ${activeIdx + 1} / ${cps.length}`;
    this.checkpointTitle.textContent = cp.title;
    this.checkpointXpPill.textContent = `+${cp.xpReward} XP`;
    this.btnPrevCheckpoint.disabled = activeIdx <= 0;
    this.btnNextCheckpoint.disabled = activeIdx >= cps.length - 1;

    // 3. Checkpoint Bonfire Stage Map (compact window if > 14 stages so huge essays stay crisp)
    this.checkpointMap.innerHTML = "";
    let start = 0;
    let end = cps.length;
    if (cps.length > 14) {
      start = Math.max(0, activeIdx - 5);
      end = Math.min(cps.length, start + 12);
      if (end - start < 12) start = Math.max(0, end - 12);
    }

    for (let i = start; i < end; i++) {
      const nodeCP = cps[i];
      const btn = document.createElement("button");
      btn.type = "button";
      let cls = "checkpoint-node";
      if (i === activeIdx) cls += " active";
      else if (nodeCP.completed) cls += " cleared";
      btn.className = cls;
      btn.setAttribute("data-testid", `checkpoint-node-${i}`);
      btn.title = `${nodeCP.title} (${nodeCP.wordCount} words, ${(nodeCP.images || []).length} images, ${nodeCP.rabbitHoles.length} rabbit holes)`;

      const icon = nodeCP.completed ? "🔥" : (i === activeIdx ? "◉" : "○");
      const starsStr = nodeCP.stars > 0 ? ` ${"★".repeat(nodeCP.stars)}` : "";
      btn.innerHTML = `<span>${icon} ${i + 1}</span>${starsStr ? `<span class="checkpoint-node-stars">${starsStr}</span>` : ""}`;

      btn.addEventListener("click", () => this.selectCheckpoint(i));
      this.checkpointMap.appendChild(btn);
    }

    // 4. Right-Side Gadgets Rail: Rabbit Holes + Visual Artifacts + Easter Eggs & Badges
    this.renderImageArtifactsDeck(cp);
    this.renderRabbitHolesDeck(cp);
    this.renderEasterEggsGadget();
    if (this.gadgetsRailCount) {
      const hasArtifacts = (cp.images || []).length > 0;
      const activeGadgets = hasArtifacts ? 3 : 2;
      this.gadgetsRailCount.textContent = `${activeGadgets} active`;
    }
  }

  renderEasterEggsGadget() {
    if (!this.easterEggsList || !this.activeBookmark) return;
    const g = this.latestGamelogy || { badges: [] };
    const badges = g.badges || [];
    if (this.easterEggsCount) {
      this.easterEggsCount.textContent = `${badges.length} unlocked`;
    }

    const hasDeepDiver = (this.activeBookmark.depth || 0) > 0 || badges.some((b) => b.id === "rabbit_hole_diver");
    const streakVal = Math.min(50, this.currentStreak || 0);
    const hasFlowState = streakVal >= 50 || badges.some((b) => b.id === "combo_master");

    this.easterEggsList.innerHTML = `
      <div class="easter-egg-item${hasDeepDiver ? " unlocked" : ""}">
        <div class="easter-egg-copy">
          <span class="easter-egg-name">${hasDeepDiver ? "✨ Deep Diver" : "🔒 Hidden Egg · Deep Diver"}</span>
          <span class="easter-egg-hint">${hasDeepDiver ? `Reached Depth ${Math.max(1, this.activeBookmark.depth || 1)} via inline link` : "Dive into a Rabbit Hole link"}</span>
        </div>
        <span class="${hasDeepDiver ? "checkpoint-xp-pill" : "gadget-pill"}">${hasDeepDiver ? "+50 XP" : "Depth 0"}</span>
      </div>
      <div class="easter-egg-item${hasFlowState ? " unlocked" : ""}">
        <div class="easter-egg-copy">
          <span class="easter-egg-name">${hasFlowState ? "⚡ Flow State" : "🔒 Hidden Egg · Flow State"}</span>
          <span class="easter-egg-hint">Hit a 50-key zero-error streak</span>
        </div>
        <span class="${hasFlowState ? "checkpoint-xp-pill" : "gadget-pill"}">${hasFlowState ? "Unlocked" : `${streakVal} / 50`}</span>
      </div>
    `;

    if (this.uselessTagGadget) {
      const bm = this.activeBookmark;
      const uselessTag = bm.uselessTag || "vibe-certified";
      this.uselessTagGadget.classList.remove("hidden");
      this.uselessTagGadget.innerHTML = `
        <span class="useless-tag-gadget-label" title="Auto-assigned useless tag">✨ <strong>${this.escapeHTML(uselessTag)}</strong></span>
        <button type="button" class="btn-stage-nav" data-testid="gadget-reroll-useless" title="Re-roll useless tag">🎲 Re-roll</button>
      `;
      this.uselessTagGadget.querySelector('[data-testid="gadget-reroll-useless"]').addEventListener("click", () => {
        this.updateBookmarkTags(bm.id, { rerollUseless: true });
      });
    }
  }

  renderRabbitHolesDeck(cp) {
    const holes = (cp && cp.rabbitHoles) ? cp.rabbitHoles : [];
    const discoveredCount = holes.filter((h) => h.discovered).length;
    this.rabbitHoleSummary.textContent = holes.length > 0
      ? `${discoveredCount} / ${holes.length} found`
      : `0 / 0`;

    this.rabbitHoleGrid.innerHTML = "";
    if (holes.length === 0) {
      this.rabbitHoleGrid.innerHTML = `<span class="rabbithole-empty">No outbound links in this checkpoint. Advance stages to uncover new rabbit holes.</span>`;
      return;
    }

    holes.forEach((rh) => {
      const card = document.createElement("div");
      let cls = "rabbithole-card";
      if (rh.visited) cls += " visited";
      else if (rh.discovered) cls += " discovered";
      card.className = cls;
      card.setAttribute("data-testid", "rabbithole-card");
      card.setAttribute("data-rabbithole-id", rh.id);

      const statusText = rh.visited ? "Visited 🐇" : (rh.discovered ? "Discovered ✨" : "Signal");

      card.innerHTML = `
        <div class="rh-card-top">
          <span class="rh-label" title="${this.escapeAttr(rh.label)}">${this.escapeHTML(rh.label)}</span>
          <span class="rh-status" data-testid="rabbithole-status">${statusText}</span>
        </div>
        <div class="rh-host">${this.escapeHTML(rh.host)}</div>
        <div class="rh-actions">
          <button type="button" class="btn-dive" data-testid="rabbithole-dive-btn">Dive 🐇 (+50 XP)</button>
          <a class="rh-ext-link" href="${this.escapeAttr(rh.url)}" target="_blank" rel="noopener noreferrer">Source ↗</a>
        </div>
      `;

      card.querySelector(".btn-dive").addEventListener("click", () => {
        this.scrapeBookmark(rh.url, {
          parentId: this.activeBookmark.id,
          parentLabel: rh.label,
          rabbitHoleId: rh.id,
        });
      });

      this.rabbitHoleGrid.appendChild(card);
    });
  }

  getActiveCheckpoint() {
    if (!this.activeBookmark || !this.activeBookmark.checkpoints) return null;
    return this.activeBookmark.checkpoints[this.activeBookmark.activeCheckpoint] || null;
  }

  loadActiveCheckpointIntoBuffer() {
    const cp = this.getActiveCheckpoint();
    if (!cp) return;

    this.lessonText = cp.text;
    this.charIndex = 0;
    this.charStatus = new Array(this.lessonText.length).fill("pending");
    this.totalKeystrokes = 0;
    this.correctHits = 0;
    this.errorsCount = 0;
    this.startTime = null;
    this.discoveredInRun = new Set(
      (cp.rabbitHoles || []).filter((h) => h.discovered).map((h) => h.id)
    );
    if (this.timerInterval) clearInterval(this.timerInterval);

    this.renderTextBuffer();
    this.updateKeyboardTargetKey();
  }

  async checkInlineRabbitHoleDiscovery() {
    if (!this.isBookmarkPractice()) return;
    const cp = this.getActiveCheckpoint();
    if (!cp || !cp.rabbitHoles) return;

    for (const rh of cp.rabbitHoles) {
      if (rh.discovered || this.discoveredInRun.has(rh.id)) continue;
      if (rh.anchorStart >= 0 && this.charIndex >= rh.anchorEnd) {
        this.discoveredInRun.add(rh.id);
        rh.discovered = true;
        this.sound.playDiscoveryChime();
        this.highlightDiscoveredAnchor(rh);
        this.renderRabbitHolesDeck(cp);

        try {
          const res = await fetch(`/api/bookmarks/${encodeURIComponent(this.activeBookmark.id)}/rabbithole/discover`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              checkpointIndex: this.activeBookmark.activeCheckpoint,
              rabbitHoleId: rh.id,
            }),
          });
          if (res.ok) {
            const data = await res.json();
            if (data.state) this.updateStateView(data.state);
          }
        } catch (_) {}
      }
    }
  }

  highlightDiscoveredAnchor(rh) {
    for (let idx = rh.anchorStart; idx < rh.anchorEnd; idx++) {
      const span = document.getElementById(`char-${idx}`);
      if (span) span.classList.add("rabbit-discovered");
    }
  }

  // ==================== PRACTICE MODE ====================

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
      if (this.mode === "practice") this.focusInput();
    } catch (err) {
      console.error("Failed to load new lesson:", err);
    }
  }

  resetCurrentTyping() {
    if (!this.lessonText) return;
    this.charIndex = 0;
    this.charStatus = new Array(this.lessonText.length).fill("pending");
    this.totalKeystrokes = 0;
    this.correctHits = 0;
    this.errorsCount = 0;
    this.startTime = null;
    if (this.timerInterval) clearInterval(this.timerInterval);
    this.checkpointBanner.classList.add("hidden");
    this.renderTextBuffer();
    this.updateKeyboardTargetKey();
    this.focusInput();
    fetch("/api/lesson/reset", { method: "POST" });
  }

  renderKeysStrip() {
    this.keysStrip.innerHTML = "";
    this.allKeys.forEach((k) => {
      const span = document.createElement("span");
      const isUnlocked = this.unlockedKeys.includes(k);
      const isCurrent = k === this.targetKey;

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
    if (!this.lessonText) return;

    const isBookmark = this.isBookmarkPractice();
    const activeCP = isBookmark ? this.getActiveCheckpoint() : null;
    const holes = (activeCP && activeCP.rabbitHoles) ? activeCP.rabbitHoles : [];

    const findAnchorHole = (idx) => {
      for (const h of holes) {
        if (h.anchorStart >= 0 && idx >= h.anchorStart && idx < h.anchorEnd) {
          return h;
        }
      }
      return null;
    };

    const appendRangeWords = (parentEl, startIdx, endIdx) => {
      let i = startIdx;
      while (i < endIdx) {
        const wordContainer = document.createElement("span");
        wordContainer.className = "word-token";

        while (i < endIdx && this.lessonText[i] !== " ") {
          const span = document.createElement("span");
          span.className = "char-span";
          span.id = `char-${i}`;
          span.textContent = this.lessonText[i];

          const hole = findAnchorHole(i);
          if (hole) {
            span.classList.add("rabbit-anchor");
            if (hole.discovered) span.classList.add("rabbit-discovered");
          }

          if (i < this.charIndex) {
            span.classList.add(this.charStatus[i] === "hit" ? "hit" : "miss");
          } else if (i === this.charIndex) {
            span.classList.add("cursor");
          }
          wordContainer.appendChild(span);
          i++;
        }

        if (i < endIdx && this.lessonText[i] === " ") {
          const spaceSpan = document.createElement("span");
          spaceSpan.className = "char-span special-space";
          spaceSpan.id = `char-${i}`;
          spaceSpan.textContent = "␣";

          if (i < this.charIndex) {
            spaceSpan.classList.add(this.charStatus[i] === "hit" ? "hit" : "miss");
          } else if (i === this.charIndex) {
            spaceSpan.classList.add("cursor");
          }
          wordContainer.appendChild(spaceSpan);
          i++;
        }

        parentEl.appendChild(wordContainer);
      }
    };

    if (!isBookmark) {
      appendRangeWords(this.textBuffer, 0, this.lessonText.length);
      return;
    }

    // Formatted website content rendering (preserves paragraphs, headings, indented lists, blockquotes)
    const rawBlocks = (activeCP && Array.isArray(activeCP.blocks) && activeCP.blocks.length > 0)
      ? activeCP.blocks
      : [{ type: "paragraph", text: this.lessonText, start: 0, end: this.lessonText.length }];

    if (this.docFormatPill) {
      const hasList = rawBlocks.some((b) => b.type === "list-item" || b.type === "ordered-item");
      const hasQuote = rawBlocks.some((b) => b.type === "blockquote");
      const parts = [];
      if (hasList) parts.push("Indented Lists");
      if (hasQuote) parts.push("Quotes");
      this.docFormatPill.textContent = parts.length > 0
        ? `¶ Formatted Website Structure · ${parts.join(" & ")}`
        : `¶ Formatted Website Structure`;
    }

    let currentListEl = null;

    rawBlocks.forEach((blk, idx) => {
      const isList = blk.type === "list-item" || blk.type === "ordered-item";
      let contentTarget = null;

      if (isList) {
        if (!currentListEl) {
          currentListEl = document.createElement("div");
          currentListEl.className = "doc-block-list";
          currentListEl.setAttribute("role", "list");
          this.textBuffer.appendChild(currentListEl);
        }
        const depth = Math.max(1, Math.min(3, blk.depth || 1));
        const itemEl = document.createElement("div");
        itemEl.className = "doc-list-item";
        itemEl.setAttribute("data-depth", String(depth));
        itemEl.setAttribute("data-testid", "doc-list-item");
        itemEl.setAttribute("role", "listitem");

        const markerEl = document.createElement("span");
        markerEl.className = "doc-list-marker";
        markerEl.setAttribute("aria-hidden", "true");
        let marker = "•";
        if (blk.type === "ordered-item") {
          marker = `${blk.order || 1}.`;
        } else if (depth === 2) {
          marker = "◦";
        } else if (depth >= 3) {
          marker = "▪";
        }
        markerEl.setAttribute("data-marker", marker);

        contentTarget = document.createElement("div");
        contentTarget.className = "doc-list-content";

        itemEl.appendChild(markerEl);
        itemEl.appendChild(contentTarget);
        currentListEl.appendChild(itemEl);
      } else {
        currentListEl = null;
        if (blk.type === "blockquote") {
          contentTarget = document.createElement("blockquote");
          contentTarget.className = "doc-block-quote";
          contentTarget.setAttribute("data-testid", "doc-block-quote");
        } else if (blk.type === "subheading") {
          contentTarget = document.createElement("div");
          contentTarget.className = "doc-block-heading";
          contentTarget.setAttribute("data-testid", "doc-block-heading");
        } else {
          contentTarget = document.createElement("div");
          contentTarget.className = "doc-block-paragraph";
          contentTarget.setAttribute("data-testid", "doc-block-paragraph");
        }
        this.textBuffer.appendChild(contentTarget);
      }

      const start = Math.max(0, blk.start || 0);
      const end = Math.min(this.lessonText.length, blk.end || this.lessonText.length);
      appendRangeWords(contentTarget, start, end);

      // Bridge space between this block and the next block so Space flows smoothly without Enter friction
      const nextBlock = rawBlocks[idx + 1];
      if (nextBlock && end < this.lessonText.length && this.lessonText[end] === " ") {
        const bridge = document.createElement("span");
        bridge.className = "char-span special-space doc-block-space-bridge";
        bridge.id = `char-${end}`;
        bridge.title = "Press Space to continue to next block";
        bridge.textContent = "␣";
        if (end < this.charIndex) {
          bridge.classList.add(this.charStatus[end] === "hit" ? "hit" : "miss");
        } else if (end === this.charIndex) {
          bridge.classList.add("cursor");
        }
        contentTarget.appendChild(bridge);
      }
    });
  }

  updateKeyboardTargetKey() {
    document.querySelectorAll(".svg-key.target").forEach((el) => el.classList.remove("target"));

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
    if (this.isMobile || !this.authenticated || !this.lessonText) return;

    if (e.ctrlKey && e.key === "ArrowLeft") {
      e.preventDefault();
      this.resetCurrentTyping();
      return;
    }
    if (e.ctrlKey && e.key === "ArrowRight") {
      e.preventDefault();
      if (this.isBookmarkPractice()) {
        const next = (this.activeBookmark.activeCheckpoint + 1) % this.activeBookmark.checkpoints.length;
        this.selectCheckpoint(next);
      } else {
        this.loadNewLesson();
      }
      return;
    }
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === "Tab") {
      e.preventDefault();
      return;
    }

    if (e.key.length !== 1 && e.key !== "Backspace") return;
    e.preventDefault();

    if (!this.startTime) {
      this.startTime = Date.now();
      this.timerInterval = setInterval(() => this.updateLiveMetrics(), 200);
    }

    const expectedChar = this.lessonText[this.charIndex];
    const typedChar = e.key;

    const pressedKeyEl = document.getElementById(`key-${e.code}`);
    if (pressedKeyEl) {
      pressedKeyEl.classList.add("depressed");
      setTimeout(() => pressedKeyEl.classList.remove("depressed"), 120);
    }

    this.totalKeystrokes++;

    if (typedChar === expectedChar) {
      this.sound.playKeyClick(false);
      this.correctHits++;
      this.charStatus[this.charIndex] = "hit";

      const curSpan = document.getElementById(`char-${this.charIndex}`);
      if (curSpan) {
        curSpan.classList.remove("cursor", "miss");
        curSpan.classList.add("hit");
      }

      this.charIndex++;
      this.checkInlineRabbitHoleDiscovery();

      if (this.charIndex < this.lessonText.length) {
        const nextSpan = document.getElementById(`char-${this.charIndex}`);
        if (nextSpan) nextSpan.classList.add("cursor");
        this.updateKeyboardTargetKey();
      } else {
        if (this.isBookmarkPractice()) {
          this.finishCheckpoint();
        } else {
          this.finishLesson();
        }
        return;
      }

      this.sendKeystrokeTelemetry(expectedChar, true);
    } else {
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
    const wpm = elapsedMinutes > 0 ? words / elapsedMinutes : 0.0;
    const accuracy = this.totalKeystrokes > 0 ? (this.correctHits / this.totalKeystrokes) * 100 : 100;

    this.metricSpeed.textContent = `${wpm.toFixed(1)}wpm`;
    this.metricAccuracy.textContent = `${Math.round(accuracy)}%`;
  }

  async sendKeystrokeTelemetry(key, hit) {
    try {
      const res = await fetch("/api/keystroke", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ key, hit }),
      });
      if (res.ok) {
        const data = await res.json();
        this.currentStreak = data.accuracyStreak || 0;
        this.accuracyStreakText.textContent = data.accuracyStreak > 0
          ? `Streak: ${data.accuracyStreak} keys without error.`
          : "No accuracy streaks.";
        if (data.comboMultiplier) {
          this.hudCombo.textContent = `x${data.comboMultiplier}`;
          this.hudCombo.classList.toggle("hot", data.comboMultiplier >= 2);
        }
        if (this.isBookmarkPractice()) {
          this.renderEasterEggsGadget();
        }
      }
    } catch (_) {}
  }

  async finishCheckpoint() {
    if (this.timerInterval) clearInterval(this.timerInterval);
    this.sound.playCheckpointCleared();

    const durationSecs = Math.max(0.5, (Date.now() - this.startTime) / 1000.0);
    const elapsedMinutes = durationSecs / 60.0;
    const words = this.correctHits / 5.0;
    const wpm = elapsedMinutes > 0 ? words / elapsedMinutes : 0.0;
    const accuracy = this.totalKeystrokes > 0 ? (this.correctHits / this.totalKeystrokes) * 100 : 100;

    try {
      const res = await fetch(`/api/bookmarks/${encodeURIComponent(this.activeBookmark.id)}/checkpoint/complete`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          index: this.activeBookmark.activeCheckpoint,
          speedWpm: parseFloat(wpm.toFixed(1)),
          accuracy: parseFloat(accuracy.toFixed(1)),
          errors: this.errorsCount,
          durationSecs,
        }),
      });
      if (res.ok) {
        const data = await res.json();
        this.activeBookmark = data.bookmark;
        this.breadcrumbs = data.breadcrumbs || this.breadcrumbs;
        if (data.state) {
          this.bookmarks = data.state.bookmarks || this.bookmarks;
          this.updateStateView(data.state);
        }
        this.renderBookmarkList();
        this.renderQuestHud();
        this.refreshFileTree();

        // Show Gamelogy Checkpoint Cleared Banner
        const sum = data.summary;
        this.bannerStars.textContent = "★".repeat(sum.stars) + "☆".repeat(3 - sum.stars);
        this.bannerHeading.textContent = sum.questCompleted
          ? `Quest Complete! "${this.activeBookmark.title}"`
          : `Checkpoint Cleared: ${sum.checkpointTitle}`;
        this.bannerXp.textContent = `+${sum.xpEarned} XP (x${sum.comboMultiplier} Combo)`;
        this.bannerBadges.innerHTML = (sum.newlyUnlockedBadges || [])
          .map((b) => `<span class="badge-chip">${b.icon} ${this.escapeHTML(b.name)}</span>`)
          .join("");
        this.btnBannerNext.textContent = sum.questCompleted ? "Replay Stage" : "Next Checkpoint →";
        this.checkpointBanner.classList.remove("hidden");
      }
    } catch (err) {
      console.error("Failed to complete checkpoint:", err);
    }
  }

  async finishLesson() {
    if (this.timerInterval) clearInterval(this.timerInterval);
    const durationSecs = (Date.now() - this.startTime) / 1000.0;
    const elapsedMinutes = durationSecs / 60.0;
    const words = this.correctHits / 5.0;
    const wpm = elapsedMinutes > 0 ? words / elapsedMinutes : 0.0;
    const accuracy = this.totalKeystrokes > 0 ? (this.correctHits / this.totalKeystrokes) * 100 : 100;
    const score = Math.max(0, Math.round(wpm * (accuracy / 100) * 8));

    const payload = {
      speedWpm: parseFloat(wpm.toFixed(1)),
      accuracy: parseFloat(accuracy.toFixed(1)),
      score,
      errors: this.errorsCount,
      totalKeys: this.totalKeystrokes,
      durationSecs,
    };

    try {
      const res = await fetch("/api/lesson/complete", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      if (res.ok) {
        const data = await res.json();
        this.updateStateView(data.state);
        if (data.unlockedNewKey) {
          this.showToast(`Calibrated '${this.targetKey}' — unlocked '${data.state.currentKey}'!`, "success");
        }
      }
    } catch (err) {
      console.error("Failed to complete lesson:", err);
    }

    setTimeout(() => this.loadNewLesson(), 600);
  }

  renderGamelogyHud(g) {
    if (!g) return;
    this.latestGamelogy = g;
    this.hudLevel.textContent = `Lvl ${g.level || 1}`;
    this.hudRank.textContent = g.rankTitle || "Novice Scribe";
    this.hudXpFill.style.width = `${Math.min(100, g.levelProgress || 0)}%`;
    this.hudXpText.textContent = `${g.xp || 0} XP`;
    const combo = g.comboMultiplier || 1;
    this.hudCombo.textContent = `x${combo}`;
    this.hudCombo.classList.toggle("hot", combo >= 2);

    this.badgesStrip.innerHTML = (g.badges || [])
      .map((b) => `<span class="badge-chip" data-testid="badge-chip" title="${this.escapeAttr(b.description)}">${b.icon} ${this.escapeHTML(b.name)}</span>`)
      .join("");
    if (this.isBookmarkPractice()) {
      this.renderEasterEggsGadget();
    }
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

    this.currentStreak = state.accuracyStreak || 0;
    this.accuracyStreakText.textContent = state.accuracyStreak > 0
      ? `Streak: ${state.accuracyStreak} keys without error.`
      : "No accuracy streaks.";

    const goalPercent = Math.min(100, Math.round(state.dailyGoalProgress || 0));
    this.dailyGoalFill.style.width = `${goalPercent}%`;
    this.dailyGoalText.textContent = `${goalPercent}% / ${state.dailyGoalMinutes || 30} minutes`;

    if (state.gamelogy) {
      this.renderGamelogyHud(state.gamelogy);
    }

    if (Array.isArray(state.folders) && state.folders.length > 0) {
      this.folders = state.folders;
      this.renderFolderSelectors();
    }

    if (Array.isArray(state.bookmarks)) {
      this.bookmarks = state.bookmarks;
      this.updateBookmarksTabCount(state.bookmarks.length);
    }
  }

  escapeHTML(str) {
    return String(str)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;");
  }

  escapeAttr(str) {
    return this.escapeHTML(str).replace(/"/g, "&quot;");
  }
}

document.addEventListener("DOMContentLoaded", () => {
  window.kaiboard = new KeybrApp();
});
