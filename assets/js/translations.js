// ============================================
// SYSTÈME DE TRADUCTIONS FR / EN / ES
// ============================================

(function () {
  const STORAGE_KEY = "lang";
  const DEFAULT_LANG = "fr";

  const translations = {
    fr: {
      // Navbar
      navHome: "Accueil",
      navCatalog: "Catalogue",
      searchPlaceholder: "recherche",
      accountBtn: "Compte",
      
      // Page titles
      pageTitleHome: "Groupie Tracker",
      pageTitleCatalog: "Catalogue – Groupie Tracker",
      pageTitleArtist: "Artiste – Groupie Tracker",
      
      // Catalogue/Results
      resultsTitle: "Catalogue",
      emptyResults: "aucun résultat pour le moment. tape un nom d'artiste.",
      
      // Login modal
      loginTitle: "connexion",
      loginEmail: "adresse mail",
      loginPassword: "mot de passe",
      loginSubmit: "se connecter",
      loginHint: "cette partie a besoin d'un backend pour fonctionner vraiment.",
      backendAlert: "la connexion réelle nécessite un backend configuré.",
      
      // Artist page
      groupLabel: "Groupe",
      soloLabel: "Solo",
      membersOne: "1 membre",
      membersOther: "{count} membres",
      unknownArtist: "Artiste inconnu",
      membersLabel: "Membres",
      creationDateLabel: "Année de création :",
      firstAlbumLabel: "Premier album",
      unknownLabel: "Inconnu",
      concertsTitle: "Concerts",
      relationsTitle: "Relations",
      backBtn: "Retour",
      prevArtist: "Artiste précédent",
      nextArtist: "Artiste suivant",
      concertsBtn: "Concerts",
      relationsBtn: "Relations",
      
      // Artist page - messages dynamiques
      noMembersInfo: "Aucune information sur les membres",
      loadingConcerts: "Chargement des concerts...",
      noConcerts: "Aucun concert programmé",
      concertsLoadError: "Erreur lors du chargement des concerts",
      noConcertsInfo: "Aucune information sur les concerts",
      artistLoadError: "Erreur lors du chargement de l'artiste",
      artistNotFound: "Artiste introuvable",
      
      // General
      apiError: "erreur de connexion à l'API.",
      backToResults: "← retour aux résultats",
      tracksTitle: "morceaux",
      nowPlayingPrefix: "en lecture :"
    },
    en: {
      // Navbar
      navHome: "Home",
      navCatalog: "Catalog",
      searchPlaceholder: "search",
      accountBtn: "Account",
      
      // Page titles
      pageTitleHome: "Groupie Tracker",
      pageTitleCatalog: "Catalog – Groupie Tracker",
      pageTitleArtist: "Artist – Groupie Tracker",
      
      // Catalogue/Results
      resultsTitle: "Catalog",
      emptyResults: "no results yet. type an artist name.",
      
      // Login modal
      loginTitle: "sign in",
      loginEmail: "email address",
      loginPassword: "password",
      loginSubmit: "sign in",
      loginHint: "this feature needs a backend to really work.",
      backendAlert: "real login requires a configured backend.",
      
      // Artist page
      groupLabel: "Band",
      soloLabel: "Solo",
      membersOne: "1 member",
      membersOther: "{count} members",
      unknownArtist: "Unknown artist",
      membersLabel: "Members",
      creationDateLabel: "Creation year:",
      firstAlbumLabel: "First album",
      unknownLabel: "Unknown",
      concertsTitle: "Concerts",
      relationsTitle: "Relations",
      backBtn: "Back",
      prevArtist: "Previous artist",
      nextArtist: "Next artist",
      concertsBtn: "Concerts",
      relationsBtn: "Relations",
      
      // Artist page - dynamic messages
      noMembersInfo: "No information about members",
      loadingConcerts: "Loading concerts...",
      noConcerts: "No scheduled concerts",
      concertsLoadError: "Error loading concerts",
      noConcertsInfo: "No information about concerts",
      artistLoadError: "Error loading artist",
      artistNotFound: "Artist not found",
      
      // General
      apiError: "API connection error.",
      backToResults: "← back to results",
      tracksTitle: "tracks",
      nowPlayingPrefix: "now playing:"
    },
    es: {
      // Navbar
      navHome: "Inicio",
      navCatalog: "Catálogo",
      searchPlaceholder: "buscar",
      accountBtn: "Cuenta",
      
      // Page titles
      pageTitleHome: "Groupie Tracker",
      pageTitleCatalog: "Catálogo – Groupie Tracker",
      pageTitleArtist: "Artista – Groupie Tracker",
      
      // Catalogue/Results
      resultsTitle: "Catálogo",
      emptyResults: "sin resultados todavía. escribe un nombre de artista.",
      
      // Login modal
      loginTitle: "iniciar sesión",
      loginEmail: "correo electrónico",
      loginPassword: "contraseña",
      loginSubmit: "iniciar sesión",
      loginHint: "esta parte necesita un backend para funcionar de verdad.",
      backendAlert: "el inicio real requiere un backend configurado.",
      
      // Artist page
      groupLabel: "Grupo",
      soloLabel: "Solista",
      membersOne: "1 miembro",
      membersOther: "{count} miembros",
      unknownArtist: "Artista desconocido",
      membersLabel: "Miembros",
      creationDateLabel: "Año de creación:",
      firstAlbumLabel: "Primer álbum",
      unknownLabel: "Desconocido",
      concertsTitle: "Conciertos",
      relationsTitle: "Relaciones",
      backBtn: "Volver",
      prevArtist: "Artista anterior",
      nextArtist: "Artista siguiente",
      concertsBtn: "Conciertos",
      relationsBtn: "Relaciones",
      
      // Artist page - dynamic messages
      noMembersInfo: "Sin información sobre los miembros",
      loadingConcerts: "Cargando conciertos...",
      noConcerts: "Sin conciertos programados",
      concertsLoadError: "Error al cargar los conciertos",
      noConcertsInfo: "Sin información sobre conciertos",
      artistLoadError: "Error al cargar el artista",
      artistNotFound: "Artista no encontrado",
      
      // General
      apiError: "error de conexión a la API.",
      backToResults: "← volver a resultados",
      tracksTitle: "canciones",
      nowPlayingPrefix: "reproduciendo:"
    }
  };

  // ==========================================
  // FONCTIONS INTERNES
  // ==========================================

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

    // Traduire les éléments avec data-i18n
    document.querySelectorAll("[data-i18n]").forEach(function (el) {
      const key = el.getAttribute("data-i18n");
      if (!key) return;
      const value = translate(key, lang);
      if (value != null) {
        el.textContent = value;
      }
    });

    // Traduire les placeholders
    document.querySelectorAll("[data-i18n-placeholder]").forEach(function (el) {
      const key = el.getAttribute("data-i18n-placeholder");
      if (!key) return;
      const value = translate(key, lang);
      if (value != null) {
        el.setAttribute("placeholder", value);
      }
    });

    // Traduire les attributs title
    document.querySelectorAll("[data-i18n-title]").forEach(function (el) {
      const key = el.getAttribute("data-i18n-title");
      if (!key) return;
      const value = translate(key, lang);
      if (value != null) {
        el.setAttribute("title", value);
      }
    });

    // Traduire les attributs aria-label
    document.querySelectorAll("[data-i18n-aria-label]").forEach(function (el) {
      const key = el.getAttribute("data-i18n-aria-label");
      if (!key) return;
      const value = translate(key, lang);
      if (value != null) {
        el.setAttribute("aria-label", value);
      }
    });

    syncLangSelects(lang);
    return lang;
  }

  function setLang(lang) {
    const active = translations[lang] ? lang : DEFAULT_LANG;
    localStorage.setItem(STORAGE_KEY, active);
    applyTranslations(active);
    
    // Déclencher un événement personnalisé pour que les pages puissent réagir
    const event = new CustomEvent('languageChanged', { detail: { lang: active } });
    document.dispatchEvent(event);
    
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

  // ==========================================
  // AUTO-INIT
  // ==========================================

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }

  // ==========================================
  // API PUBLIQUE
  // ==========================================

  window.I18N = {
    translations: translations,
    getLang: getLang,
    setLang: setLang,
    applyTranslations: applyTranslations,
    t: translate
  };
})();
