##🎵 Groupie Tracker

##Présentation du projet

Groupie Tracker est un projet web qui permet d’afficher des informations sur des artistes et des groupes de musique à partir d’une API.
Le site permet de consulter les artistes, leurs informations principales ainsi que leurs concerts, à travers une interface web.

##Fonctionnement général

Le projet fonctionne avec une architecture simple client / serveur.

Le backend est développé en Go.
Il permet de lancer un serveur local, de servir les fichiers du site (HTML, CSS, JavaScript) et de fournir un accès aux données de l’API.

Le frontend est réalisé en HTML, CSS et JavaScript.
Il permet d’afficher les pages du site et de récupérer les données pour les afficher dynamiquement.

##Données et API

Les données utilisées proviennent de l’API Groupie Tracker.
Elles contiennent notamment :

1. Les artistes et groupes
2. Les membres
3. Les dates et lieux de concerts
4. Les relations entre les concerts et les artistes
5. Ces données sont récupérées et affichées selon les pages du site.

##Pages du site

Le site est composé de plusieurs pages :

- Page d’accueil (index.html)
Elle permet d’accéder au site et à la recherche d’artistes.
- Page catalogue (catalogue.html)
Elle affiche la liste des artistes sous forme de cartes cliquables.
- Page artiste (artist.html)
Elle affiche les informations détaillées d’un artiste :
nom, image, nombre de membres, année de création, premier album, concerts et relations.

La navigation se fait via la navbar ou en cliquant sur les cartes artistes.
Le bouton « Retour » permet de revenir à la page catalogue.

##Gestion des langues

Le site est disponible en trois langues :
- Français
- Anglais
- Espagnol

La langue est choisie depuis la navbar.
Le choix est conservé lors de la navigation entre les pages.
Les textes de l’interface sont traduits dynamiquement en JavaScript.

##Recherche

Une barre de recherche est disponible dans la navbar.
Elle permet de rechercher un artiste par son nom et d’accéder à sa page.

Pour lancer le projet

Prérequis :
Go installé

Lancement :
go run main.go

Puis ouvrir le site à l’adresse suivante :
http://localhost:8080

##Conclusion

Ce projet nous a permis de mieux comprendre le fonctionnement d’un projet web complet.
Il nous a permis de progresser sur la conception d’interfaces web et sur l’utilisation d’une API pour afficher des données dynamiquement.