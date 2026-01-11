(function () {
  const STORAGE_KEY = "lang";
  const DEFAULT_LANG = "fr";

  const translations = {
    fr: {
      searchPlaceholder: "recherche",
      resultsTitle: "résultats",
      loginTitle: "connexion",
      loginEmail: "adresse mail",
      loginPassword: "mot de passe",
      loginSubmit: "se connecter",
      loginHint: "cette partie a besoin d’un backend pour fonctionner vraiment.",
      emptyResults: "aucun résultat pour le moment. tape un nom d’artiste.",
      apiError: "erreur de connexion à l’API.",
      backendAlert: "la connexion réelle nécessite un backend configuré.",
      groupLabel: "Groupe",
      soloLabel: "Solo",
      membersOne: "1 membre",
      membersOther: "{count} membres",
      unknownArtist: "Artiste inconnu",
      backToResults: "← retour aux résultats",
      tracksTitle: "morceaux",
      nowPlayingPrefix: "en lecture :",
      pageTitleHome: "Groupie Tracker",
      pageTitleArtist: "artiste – groupie tracker",
      membersLabel: "Membres",
      creationDateLabel: "Année de création :",
      concertsTitle: "Concerts"
    },
    en: {
      searchPlaceholder: "search",
      resultsTitle: "results",
      loginTitle: "sign in",
      loginEmail: "email address",
      loginPassword: "password",
      loginSubmit: "sign in",
      loginHint: "this feature needs a backend to really work.",
      emptyResults: "no results yet. type an artist name.",
      apiError: "API connection error.",
      backendAlert: "real login requires a configured backend.",
      groupLabel: "Band",
      soloLabel: "Solo",
      membersOne: "1 member",
      membersOther: "{count} members",
      unknownArtist: "Unknown artist",
      backToResults: "← back to results",
      tracksTitle: "tracks",
      nowPlayingPrefix: "now playing:",
      pageTitleHome: "Groupie Tracker",
      pageTitleArtist: "artist – groupie tracker",
      membersLabel: "Members",
      creationDateLabel: "Creation year:",
      concertsTitle: "Concerts"
    },
    es: {
      searchPlaceholder: "buscar",
      resultsTitle: "resultados",
      loginTitle: "iniciar sesión",
      loginEmail: "correo electrónico",
      loginPassword: "contraseña",
      loginSubmit: "iniciar sesión",
      loginHint: "esta parte necesita un backend para funcionar de verdad.",
      emptyResults: "sin resultados todavía. escribe un nombre de artista.",
      apiError: "error de conexión a la API.",
      backendAlert: "el inicio real requiere un backend configurado.",
      groupLabel: "Grupo",
      soloLabel: "Solista",
      membersOne: "1 miembro",
      membersOther: "{count} miembros",
      unknownArtist: "Artista desconocido",
      backToResults: "← volver a resultados",
      tracksTitle: "canciones",
      nowPlayingPrefix: "reproduciendo:",
      pageTitleHome: "Groupie Tracker",
      pageTitleArtist: "artista – groupie tracker",
      membersLabel: "Miembros",
      creationDateLabel: "Año de creación:",
      concertsTitle: "Conciertos"
    }
  };

  function getLang() {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved && translations[saved]) return saved;
    return DEFAULT_LANG;
  }

  function translate(key, lang) {
    const active = translations[lang] ? lang : getLang();
    const pack = translations[active] || translations[DEFAULT_LANG];
    if (pack && Object.prototype.hasOwnProperty.call(pack, key)) {
      return pack[key];
    }
    const fallbackPack = translations[DEFAULT_LANG];
    if (fallbackPack && Object.prototype.hasOwnProperty.call(fallbackPack, key)) {
      return fallbackPack[key];
    }
    return key;
  }

  function syncLangSelects(lang) {
    const selects = document.querySelectorAll(".lang-select");
    selects.forEach(function (select) {
      if (select && select.value !== lang) {
        select.value = lang;
      }
    });
  }

  function applyTranslations(preferredLang) {
    const lang = translations[preferredLang] ? preferredLang : getLang();
    const dict = translations[lang] || translations[DEFAULT_LANG];

    document.documentElement.lang = lang;

    document.querySelectorAll("[data-i18n]").forEach(function (el) {
      const key = el.getAttribute("data-i18n");
      if (!key) return;
      const value = translate(key, lang);
      if (value != null) {
        el.textContent = value;
      }
    });

    document.querySelectorAll("[data-i18n-placeholder]").forEach(function (el) {
      const key = el.getAttribute("data-i18n-placeholder");
      if (!key) return;
      const value = translate(key, lang);
      if (value != null) {
        el.setAttribute("placeholder", value);
      }
    });

    syncLangSelects(lang);
    return lang;
  }

  function setLang(lang) {
    const active = translations[lang] ? lang : DEFAULT_LANG;
    localStorage.setItem(STORAGE_KEY, active);
    applyTranslations(active);
    return active;
  }

  function initSelectHandler() {
    document.addEventListener("change", function (event) {
      const target = event.target;
      if (!target || !target.matches(".lang-select")) return;
      setLang(target.value);
    });
  }

  function init() {
    const lang = getLang();
    applyTranslations(lang);
    initSelectHandler();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }

  window.I18N = {
    translations: translations,
    getLang: getLang,
    setLang: setLang,
    applyTranslations: applyTranslations,
    t: translate
  };
})();
