# Mode batch (`-batch`)

`-batch` lance un grand nombre de simulations sans ouvrir la fenêtre et écrit une ligne CSV par simulation. On peut comparer plusieurs paramètres en une seule fois, pour étudier la question : « quand il y a plus d'étudiants, le restaurant tient-il le coup, et quel levier est le plus utile ? »

## 1. Paramètres réglables

| Option | Signification | Valeur par défaut |
|---|---|---|
| `-batch` | Simulations groupées, sans fenêtre | désactivé |
| `-runs` | Nombre de répétitions par jeu de paramètres | 3 |
| `-students` | Nombre d'étudiants par jour, plusieurs valeurs possibles, ex. `500,1000,2000` | 1000 |
| `-step` | Temps simulé à chaque pas | 100ms |
| `-cashiers` | Nombre de caissiers, 1 ou 2, plusieurs valeurs possibles | 1,2 |
| `-meal` | `lunch`, `dinner` ou `both` | both |
| `-service` | Temps de service du plat principal, plusieurs valeurs possibles, ex. `2s,1s` | 2s |
| `-payment` | Temps de paiement | 4s |
| `-restock` | Temps de réapprovisionnement | 10s |
| `-out` | Fichier CSV de sortie | results.csv |

## 2. Colonnes de sortie

Chaque simulation produit une ligne CSV, avec 23 colonnes :

| Colonne | Signification |
|---|---|
| `day_students` | Nombre d'étudiants par jour (valeur de `-students`) |
| `meal` | Repas : `lunch` ou `dinner` |
| `cashiers` | Nombre de caissiers |
| `service_s` | Temps de service du plat principal (secondes) |
| `payment_s` | Temps de paiement (secondes) |
| `restock_s` | Temps de réapprovisionnement (secondes) |
| `run` | Numéro de la répétition |
| `students` | Nombre réel d'étudiants pour ce repas |
| `duration_min` | Temps simulé (minutes, y compris les 30 minutes avant l'ouverture) |
| `completed` | Nombre d'étudiants servis jusqu'au bout |
| `abandoned` | Nombre d'étudiants ayant abandonné |
| `abandon_rate` | Taux d'abandon |
| `avg_wait_s` | Attente moyenne, tous postes confondus (secondes) |
| `avg_wait_starter1_s` | Attente moyenne à l'entrée 1 (secondes) |
| `avg_wait_starter2_s` | Attente moyenne à l'entrée 2 (secondes) |
| `avg_wait_main_s` | Attente moyenne au plat principal (secondes) |
| `avg_wait_cashier_s` | Attente moyenne à la caisse (secondes) |
| `max_wait_main_s` | Attente maximale au plat principal (secondes) |
| `max_wait_cashier_s` | Attente maximale à la caisse (secondes) |
| `max_queue` | Longueur maximale de la file (personnes) |
| `meals_per_min` | Repas servis par minute |
| `util_cook_pct` | Temps occupé du cuisinier en % du temps simulé (service + réapprovisionnement) |
| `util_cashier_pct` | Temps occupé moyen par caissier, en % |

## 3. Expériences

Comme le déjeuner accueille le plus d'étudiants (65 % du total de la journée), les expériences ci-dessous portent sur le déjeuner. Elles sont réalisées sur le système actuel (branche `feature/more_real_simulation`, commit `20f3169`). Sauf mention contraire : 2 caissiers, 2 secondes de service du plat principal, 4 secondes de paiement, 10 secondes de réapprovisionnement ; chaque jeu de paramètres est répété 5 fois et on prend la moyenne, avec `-step 250ms`. Le « nombre d'étudiants par jour » est le total déjeuner + dîner. Taux d'abandon = nombre d'étudiants ayant abandonné ÷ nombre d'étudiants entrés dans le restaurant.

### Expériences 1 et 2 : la demande

**Question :** à partir de quand le restaurant n'arrive-t-il plus à suivre quand il y a plus d'étudiants ? On ne change que le nombre d'étudiants, tout le reste est fixe.

```
go run ./SimuResto/cmd/simuresto -batch -runs 5 -students 400,800,1200,1600,2000 -cashiers 2 -meal lunch -step 250ms -out results/e1_demand.csv
go run ./SimuResto/cmd/simuresto -batch -runs 5 -students 100,200,300,400,500,600,700,800,900,1000 -cashiers 2 -meal lunch -step 250ms -out results/e2_low.csv
```

| Étudiants par jour | Étudiants au déjeuner | Taux d'abandon | Servis jusqu'au bout | Repas par minute |
|---|---|---|---|---|
| 100 | 65 | 0,0 % | 65 | 0,39 |
| 200 | 130 | 0,3 % | 130 | 0,77 |
| 300 | 195 | 1,2 % | 193 | 1,14 |
| 400 | 260 | 2,8 % | 253 | 1,51 |
| 500 | 325 | 4,4 % | 311 | 1,83 |
| 600 | 390 | 8,1 % | 358 | 2,11 |
| 700 | 455 | 9,1 % | 414 | 2,45 |
| 800 | 520 | 12,2 % | 457 | 2,69 |
| 900 | 585 | 14,4 % | 501 | 2,94 |
| 1000 | 650 | 16,2 % | 544 | 3,22 |
| 1200 | 780 | 21,4 % | 613 | 3,65 |
| 1600 | 1040 | 29,6 % | 732 | 4,29 |
| 2000 | 1300 | 36,9 % | 820 | 4,74 |

Les paliers de 400 et 800 étudiants ont été réalisés dans les deux expériences ; on a regroupé les 10 simulations pour la moyenne.

**Interprétation :** le taux d'abandon augmente progressivement avec le nombre d'étudiants, sans point de rupture net ; il s'accélère nettement entre 400 et 500 étudiants par jour environ. Le nombre d'étudiants servis progresse de plus en plus lentement, et le débit se rapproche de 5 repas par minute.

En convertissant le taux d'abandon en « nombre maximal d'étudiants accueillis par jour » (interpolation, marge d'erreur d'environ ±100 étudiants) :

| Taux d'abandon acceptable | Nombre maximal d'étudiants par jour |
|---|---|
| 2 % | environ 350 |
| 5 % | environ 520 |
| 10 % | environ 730 |
| 15 % | environ 930 |
| 20 % | environ 1150 |

Quand il y a peu d'étudiants, les résultats varient davantage d'une simulation à l'autre (pour 400 étudiants par jour, le taux d'abandon d'une simulation va de 1,5 % à 6 %) ; il faut donc être prudent sur les petites différences à faible affluence.

### Expérience 3 : quel levier est le plus utile ?

**Question :** quand la demande augmente, que faut-il changer pour réduire le plus le taux d'abandon ? On fixe le niveau de demande et on ne change qu'un seul levier à la fois. Nombre d'étudiants par jour : 1000 (actuel), 1120 (+12 %), 1200 (+20 %), 1480 (+48 %). Les chiffres des tableaux sont des taux d'abandon ; la colonne en gras correspond au réglage actuel.

**3a Temps de réapprovisionnement**

```
go run ./SimuResto/cmd/simuresto -batch -runs 5 -students 1000,1120,1200,1480 -cashiers 2 -meal lunch -restock 10s,7s,5s -step 250ms -out results/e3a_restock.csv
```

| Étudiants par jour | **10 s** | 7 s | 5 s |
|---|---|---|---|
| 1000 | 16,9 % | 15,1 % | 14,5 % |
| 1120 | 20,0 % | 16,2 % | 16,2 % |
| 1200 | 20,7 % | 17,7 % | 16,7 % |
| 1480 | 26,6 % | 22,6 % | 21,9 % |

Avec la règle actuelle du moteur pour le réapprovisionnement (un plat n'est réapprovisionné qu'une fois épuisé), un réapprovisionnement plus rapide réduit le taux d'abandon de 2 à 5 points ; à 1000 étudiants, l'attente à l'entrée 1 passe de 52 s à 35 s et l'attente au plat principal de 25 s à 12 s. Passer de 10 s à 7 s apporte le plus ; passer ensuite à 5 s apporte très peu. À 5 s, le taux d'abandon pour 1120 étudiants (16,2 %) est proche de celui d'aujourd'hui pour 1000 (16,9 %) : cela compense à peu près une hausse de 12 %, mais pas de 48 %.

**3b Temps de service du plat principal**

```
go run ./SimuResto/cmd/simuresto -batch -runs 5 -students 1000,1120,1200,1480 -cashiers 2 -meal lunch -service 2s,1500ms,1s -step 250ms -out results/e3b_service.csv
```

| Étudiants par jour | **2 s** | 1,5 s | 1 s |
|---|---|---|---|
| 1000 | 16,1 % | 17,4 % | 16,2 % |
| 1120 | 21,3 % | 19,7 % | 19,4 % |
| 1200 | 22,3 % | 21,2 % | 18,3 % |
| 1480 | 27,7 % | 26,5 % | 25,0 % |

En divisant le temps de service par deux, le taux d'abandon baisse de 3 à 4 points au maximum, et pas du tout à 1000 étudiants (dans la marge du bruit). L'attente au plat principal n'est presque pas réduite (de 25 s à 23 s à 1000 étudiants).

**3c Nombre de caissiers**

```
go run ./SimuResto/cmd/simuresto -batch -runs 5 -students 1000,1120,1200,1480 -cashiers 1,2 -meal lunch -step 250ms -out results/e3c_cashiers.csv
```

| Étudiants par jour | 1 caissier | **2 caissiers** |
|---|---|---|
| 1000 | 25,0 % | 18,2 % |
| 1120 | 27,2 % | 19,4 % |
| 1200 | 27,4 % | 20,8 % |
| 1480 | 38,3 % | 27,1 % |

Sans le deuxième caissier, le taux d'abandon augmente de 7 à 11 points : c'est le plus fort effet des trois leviers. Fait intéressant : l'attente à la caisse elle-même reste courte (environ 5 s avec 1 caissier, moins de 1 s avec 2), mais l'attente à l'entrée 1 passe de 47 s à 78 s. Quand il n'y a pas assez de caissiers, l'effet se répercute sur toute la file.

Au déjeuner, le deuxième caissier est déjà ouvert (le nombre de caissiers est limité à 2). La comparaison montre donc que « le deuxième caissier est indispensable ».

### Expérience 4 : quel poste est le plus saturé ?

À partir des données des expériences 1 et 2, comparaison de l'attente moyenne à chaque poste (en secondes) :

| Étudiants par jour | Entrée 1 | Entrée 2 | Plat principal | Caisse |
|---|---|---|---|---|
| 100 | 3,9 | 0,8 | 2,1 | 0,4 |
| 300 | 11,4 | 2,3 | 8,3 | 0,5 |
| 500 | 22,4 | 4,5 | 14,5 | 0,5 |
| 800 | 45,0 | 9,2 | 22,3 | 0,6 |
| 1000 | 48,5 | 9,8 | 23,3 | 0,7 |
| 1200 | 61,5 | 11,8 | 27,3 | 0,8 |
| 2000 | 102,2 | 17,6 | 32,5 | 0,9 |

L'entrée 1 a l'attente la plus longue et celle qui augmente le plus vite ; le plat principal est intermédiaire et se stabilise au-delà de 1200 étudiants ; la caisse (avec 2 caissiers) ne fait presque pas la queue.

## 4. Conclusions

1. Le taux d'abandon augmente progressivement avec le nombre d'étudiants et s'accélère nettement entre 400 et 500 étudiants par jour environ. Avec les 1000 étudiants par jour actuels, il est d'environ 16 %.
2. En convertissant le taux d'abandon : environ 520 étudiants par jour pour rester sous 5 %, environ 730 pour rester sous 10 %.
3. Parmi les trois leviers, le deuxième caissier a le plus d'effet (sans lui, le taux d'abandon augmente de 7 à 11 points) ; vient ensuite un réapprovisionnement plus rapide (de 2 à 5 points avec la règle actuelle de réapprovisionnement) ; servir plus vite le plat principal a le moins d'effet (de 0 à 4 points, en grande partie dans la marge du bruit).
4. L'entrée 1 est le poste où l'attente est la plus longue.
5. Aucun levier seul ne compense une hausse de 48 % : à 1480 étudiants, le taux d'abandon reste supérieur à 21 % (il est de 16 % à 1000 étudiants aujourd'hui).

## 5. Fichiers de données

Les données brutes sont dans `docs/data/` :

| Fichier | Expérience |
|---|---|
| `e1_demand.csv` | Expérience 1 |
| `e2_low.csv` | Expérience 2 |
| `e3a_restock.csv` | Expérience 3a |
| `e3b_service.csv` | Expérience 3b |
| `e3c_cashiers.csv` | Expérience 3c |

`e1_demand.csv` a été produit avec une version plus ancienne et n'a pas la colonne `restock_s` (le temps de réapprovisionnement était alors fixé à la valeur par défaut, 10 s).