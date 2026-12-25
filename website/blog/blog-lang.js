/**
 * Shared blog language selector & auto-adaptation logic.
 * Uses the exact same storage key and resolver as the homepage (site-i18n.js):
 * - localStorage key: "omnivideorip_site_lang"
 * - resolver: window.resolveWebsiteLocale(preference)
 * - options: auto (follow system), zh-CN, zh-TW, en, ja
 * Preference set on the homepage is respected here, and manual changes here
 * are saved back so the homepage follows the same choice.
 */
(function () {
  var STORAGE_LANG_KEY = "omnivideorip_site_lang";
  var cfgEl = document.getElementById("blog-lang-config");
  var select = document.getElementById("blog-lang-select");
  if (!cfgEl || !select || !window.resolveWebsiteLocale) return;

  var cfg;
  try {
    cfg = JSON.parse(cfgEl.textContent);
  } catch (e) {
    return;
  }
  if (!cfg || !cfg.urls || !cfg.current) return;

  function readPref() {
    try {
      return localStorage.getItem(STORAGE_LANG_KEY) || "auto";
    } catch (e) {
      return "auto";
    }
  }

  function writePref(pref) {
    try {
      localStorage.setItem(STORAGE_LANG_KEY, pref);
    } catch (e) {}
  }

  function localizeAutoLabel(locale) {
    var autoOpt = select.querySelector('option[value="auto"]');
    if (autoOpt && window.translateSite) {
      autoOpt.textContent = window.translateSite(locale, "lang.auto");
    }
  }

  var savedPref = readPref();
  var resolvedLocale = window.resolveWebsiteLocale(savedPref);
  var currentLocale = cfg.current;

  localizeAutoLabel(resolvedLocale);
  select.value = savedPref === "auto" ? "auto" : resolvedLocale;

  // On load, adapt to stored manual preference (if user chose one on the homepage)
  // or system language when preference is "auto". Use location.replace so the
  // Back button does not bounce back into an automatic redirect loop.
  if (resolvedLocale !== currentLocale && cfg.urls[resolvedLocale]) {
    window.location.replace(cfg.urls[resolvedLocale]);
    return;
  }

  select.addEventListener("change", function (e) {
    var pref = e.target.value || "auto";
    writePref(pref);
    var targetLocale = window.resolveWebsiteLocale(pref);
    localizeAutoLabel(targetLocale);
    if (targetLocale !== currentLocale && cfg.urls[targetLocale]) {
      window.location.href = cfg.urls[targetLocale];
    }
  });

  // Mobile drawer toggle — identical to homepage
  var mobileBtn = document.getElementById("mobile-menu-btn");
  var mobileDrawer = document.getElementById("mobile-drawer");
  if (mobileBtn && mobileDrawer) {
    mobileBtn.addEventListener("click", function () {
      var isOpen = mobileDrawer.classList.toggle("open");
      mobileBtn.setAttribute("aria-expanded", String(isOpen));
    });
    mobileDrawer.querySelectorAll("a").forEach(function (a) {
      a.addEventListener("click", function () {
        mobileDrawer.classList.remove("open");
        mobileBtn.setAttribute("aria-expanded", "false");
      });
    });
  }
})();
