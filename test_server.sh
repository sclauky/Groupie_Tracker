#!/bin/bash
# Script de vérification du serveur Groupie Tracker

echo "🔍 Vérification du serveur Groupie Tracker sur http://localhost:8080"
echo "=================================================================="
echo ""

# Vérifier si le serveur répond
if ! curl -s -o /dev/null -w "" http://localhost:8080/ 2>/dev/null; then
    echo "❌ ERREUR: Le serveur ne répond pas sur localhost:8080"
    echo "   Lancez d'abord: go run main.go"
    exit 1
fi

echo "✅ Serveur actif"
echo ""

# Test 1: Page principale
echo "📄 Test 1: Page principale (/)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/)
if [ "$STATUS" -eq 200 ]; then
    echo "   ✅ Status: $STATUS - OK"
    TITLE=$(curl -s http://localhost:8080/ | grep -o "<title>.*</title>")
    echo "   📌 $TITLE"
else
    echo "   ❌ Status: $STATUS - ERREUR"
fi
echo ""

# Test 2: Fichier CSS
echo "🎨 Test 2: Fichier CSS (/styles.css)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/styles.css)
if [ "$STATUS" -eq 200 ]; then
    echo "   ✅ Status: $STATUS - OK"
    SIZE=$(curl -s http://localhost:8080/styles.css | wc -c)
    echo "   📦 Taille: $SIZE bytes"
else
    echo "   ❌ Status: $STATUS - ERREUR"
fi
echo ""

# Test 3: Image hero
echo "🖼️  Test 3: Image hero (/assets/img/interface.png)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/assets/img/interface.png)
if [ "$STATUS" -eq 200 ]; then
    echo "   ✅ Status: $STATUS - OK"
else
    echo "   ❌ Status: $STATUS - ERREUR"
fi
echo ""

# Test 4: API Artists
echo "🎵 Test 4: API Artists (/api/artists)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/api/artists)
if [ "$STATUS" -eq 200 ]; then
    echo "   ✅ Status: $STATUS - OK"
    COUNT=$(curl -s http://localhost:8080/api/artists | grep -o '"id":' | wc -l)
    echo "   🎤 Nombre d'artistes: $COUNT"
else
    echo "   ❌ Status: $STATUS - ERREUR"
fi
echo ""

# Test 5: API Search
echo "🔎 Test 5: API Search (/api/artists?search=queen)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:8080/api/artists?search=queen")
if [ "$STATUS" -eq 200 ]; then
    echo "   ✅ Status: $STATUS - OK"
    RESULT=$(curl -s "http://localhost:8080/api/artists?search=queen" | grep -o '"name":"[^"]*"' | head -1)
    echo "   🎸 Résultat: $RESULT"
else
    echo "   ❌ Status: $STATUS - ERREUR"
fi
echo ""

# Test 6: Protection fichiers .go
echo "🔒 Test 6: Protection fichiers .go (doit retourner 404)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/main.go)
if [ "$STATUS" -eq 404 ]; then
    echo "   ✅ Status: $STATUS - Fichiers .go protégés"
else
    echo "   ⚠️  Status: $STATUS - Attention: fichiers .go accessibles!"
fi
echo ""

echo "=================================================================="
echo "✨ Vérification terminée!"
echo ""
echo "Pour tester dans le navigateur:"
echo "  🌐 Page principale: http://localhost:8080"
echo "  📊 API Artists:     http://localhost:8080/api/artists"
