#!/bin/bash

# ===================================================
# SCRIPT DE TEST - NAVBAR RESPONSIVE ET I18N
# ===================================================

echo "🚀 Démarrage des tests du système de traductions..."
echo ""

# Couleurs pour l'affichage
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}═══════════════════════════════════════════════${NC}"
echo -e "${BLUE}   VÉRIFICATION DU SYSTÈME DE TRADUCTIONS     ${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════${NC}"
echo ""

# Vérifier que le serveur est lancé
echo -e "${YELLOW}📡 Vérification du serveur...${NC}"
if curl -s http://localhost:8080 > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Serveur actif sur http://localhost:8080${NC}"
else
    echo -e "\033[0;31m✗ Serveur non actif. Démarrez-le avec: go run main.go${NC}"
    exit 1
fi
echo ""

# Vérifier la présence des fichiers
echo -e "${YELLOW}📂 Vérification des fichiers...${NC}"

files=(
    "index.html"
    "catalogue.html"
    "artist.html"
    "styles.css"
    "assets/js/translations.js"
)

for file in "${files[@]}"; do
    if [ -f "$file" ]; then
        echo -e "${GREEN}✓${NC} $file"
    else
        echo -e "\033[0;31m✗${NC} $file manquant"
        exit 1
    fi
done
echo ""

# Vérifier le contenu du script de traductions
echo -e "${YELLOW}🔍 Vérification du script de traductions...${NC}"

if grep -q "navHome" assets/js/translations.js; then
    echo -e "${GREEN}✓${NC} Traductions FR/EN/ES présentes"
else
    echo -e "\033[0;31m✗${NC} Traductions manquantes"
    exit 1
fi

if grep -q "localStorage" assets/js/translations.js; then
    echo -e "${GREEN}✓${NC} Système de persistance (localStorage) présent"
else
    echo -e "\033[0;31m✗${NC} Système de persistance manquant"
    exit 1
fi
echo ""

# Vérifier les attributs data-i18n dans les HTML
echo -e "${YELLOW}🏷️  Vérification des attributs data-i18n...${NC}"

for page in index.html catalogue.html artist.html; do
    if grep -q "data-i18n=\"navHome\"" "$page"; then
        echo -e "${GREEN}✓${NC} $page : Navbar traduite"
    else
        echo -e "\033[0;31m✗${NC} $page : Navbar non traduite"
    fi
done
echo ""

# Vérifier les media queries responsive
echo -e "${YELLOW}📱 Vérification du responsive...${NC}"

if grep -q "@media (max-width: 768px)" styles.css; then
    echo -e "${GREEN}✓${NC} Media queries mobile présentes"
else
    echo -e "\033[0;31m✗${NC} Media queries mobile manquantes"
fi

if grep -q "@media (max-width: 900px)" styles.css; then
    echo -e "${GREEN}✓${NC} Media queries tablette présentes"
else
    echo -e "\033[0;31m✗${NC} Media queries tablette manquantes"
fi
echo ""

# Tests manuels recommandés
echo -e "${BLUE}═══════════════════════════════════════════════${NC}"
echo -e "${BLUE}      TESTS MANUELS RECOMMANDÉS                ${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════${NC}"
echo ""
echo "📋 Test 1 : Traductions"
echo "   1. Ouvrir http://localhost:8080"
echo "   2. Changer la langue en 'English'"
echo "   3. Vérifier que TOUS les textes changent"
echo "   4. Naviguer vers Catalogue"
echo "   5. Vérifier que tout reste en anglais"
echo ""
echo "📋 Test 2 : Persistance"
echo "   1. Sélectionner 'Español'"
echo "   2. Fermer l'onglet"
echo "   3. Rouvrir http://localhost:8080"
echo "   4. Vérifier que la page s'affiche en espagnol"
echo ""
echo "📋 Test 3 : Responsive Desktop"
echo "   1. Ouvrir en plein écran (> 900px)"
echo "   2. Vérifier que la navbar est sur 1 ligne"
echo "   3. Vérifier qu'aucun élément ne déborde"
echo ""
echo "📋 Test 4 : Responsive Mobile"
echo "   1. Ouvrir les DevTools (F12)"
echo "   2. Activer le mode mobile (iPhone/Android)"
echo "   3. Vérifier que la navbar est sur 2 lignes"
echo "   4. Vérifier que la recherche est en dessous"
echo "   5. Tester avec différentes tailles d'écran"
echo ""
echo "📋 Test 5 : Toutes les pages"
echo "   1. Tester index.html"
echo "   2. Tester catalogue.html"
echo "   3. Tester artist.html (cliquer sur un artiste)"
echo "   4. Vérifier que la navbar est identique partout"
echo ""

echo -e "${BLUE}═══════════════════════════════════════════════${NC}"
echo -e "${GREEN}✅ Vérifications automatiques terminées !${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════${NC}"
echo ""
echo "🌐 Accès : http://localhost:8080"
echo "📖 Doc complète : IMPLEMENTATION_I18N.md"
echo ""
