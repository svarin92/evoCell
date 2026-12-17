# RUNS.md — Catalogue des runs du pilote vocable

Chaque étape du projet (paliers 1 à 3) a été validée par une 
exécution reproductible. Ce catalogue consigne les commandes exactes, 
l'interprétation des options, les critères de validation de chaque 
régime et les recettes de vérification du fichier run.json — afin que 
le lecteur puisse, à sa convenance, rejouer et s'approprier chaque étape.

Prérequis : compiler les deux modules avant chaque exécution
(`go build ./...` dans `evoGo` puis dans `evoCell`). Les résultats se
lisent TOUJOURS dans `run.json` (la console PowerShell altère l'encodage 
des caractères accentués ; alors que le fichier exporté est propre).

## Options du pilote

| Option | Rôle |
|---|---|
| `-t` | Nom de la cible ou du désir (`bonheur`). Régime *target* : optimum de la courbe immunitaire. Régime *vital* : **nom** du désir, jamais une chaîne à copier. |
| `-f` | Régime de fitness : `target`, `landscape`, `neologism`, `vital` (voir ci-dessous). |
| `-g N` | Nombre de générations (0 = valeur par défaut du moteur ; les régimes *landscape* et *neologism* nécessitent environ 40 générations). Le budget de recuit des membranes suit `-g` : elles se scellent à la fin de l'exécution. |
| `-c` | Régime du tissu : `off`, `at-start` (greffé dès la génération 1), `rescue` (greffe à la génération `RescueAt`). |
| `-w` | Corpus de référence (« le monde ») : un `mot [poids]` par ligne, diffusé sous forme de gradient morphogénétique aux noyaux plastiques. |
| `-x k` | Échantillonnage d'exposition (palier 1) : *k* tirages pondérés sans remise par génération (algorithme d'Efraimidis-Spirakis). `0` = corpus intégral (environ 150 mots). Obligatoire dès 1 000 à 5 000 mots. |
| `-o` | Répertoire de sortie (tissue.dot, pool.csv). |
| `-p :8080` | Interface web (flux SSE et relecture). Obligatoire avec `-e` (le hub d'historique réside dans le moteur de rendu web). |
| `-e` | Export de l'historique complet de l'exécution (JSON auto-typé : statistiques, immununité, fragments, population). |
| `-n` | Plafond d'observation des n-grams (`1..3`, granularité variable). |

Axiome d'hygiène de cible : le nom du désir (`bonheur`) ne figure
JAMAIS dans le *corpus-monde* (hygiène mentionnée en tête de
`vocable.txt` et `vocable_2k.txt`).

## Les quatre régimes

- **target** (la visée) : convergence vers l'axiome absent — proximité
  d'édition à `-t`. Palier historique du pilote.
- **landscape** (la contemplation, palier 2) : proximité au mot réel
  le plus proche du corpus — chaque mot réel constitue un optimum parfait
  (`1,00`), dans un paysage multi-modal. Mécanismes de diversité :
  tournoi à adaptation partagée (rayon identité), plafond de 5 individus par 
  phénotype, réservoir stochastique (2 exemptés du plafond), réapprovisionnement 
  à taille constante. Anticorps pluriel : le `ncrna` ncrna répare chaque individu
  défaillant vers le mot réel le plus proche.
- **neologism** (la création, palier 2 bis) : même mesure de proximité, **mais**
  l'attestation agit comme un plafond de verre — un mot exact du corpus vaut
  la moitié de sa proximité (`0,50`), tandis qu'un voisin non attesté conserve sa 
  pleine proximité (environ `0,86` à distance 1). Le gradient oriente hors des
  centres de bassins : le bassin (*pool*) s'appuie sur le monde sans s'y reposer.
- **vital** (l'orchestrateur des intentions, palier 3) : `0,5 ×` survie
  (proximité de création, comme en régime *neologism*) `+ 0,5 ×` désir (profil
  morphologique du nom passé à `-t` — ses 2- et 3-grammes — filtré par les
  attestations du monde). Le bassin (*pool*) rime avec le désir sans jamais le
  prononcer ; sous l'effet d'un double plafond de verre : les mots attestés et 
  le nom exact du désir. Le désir agit par la sélection, jamais par réparation.

## Exécutions de référence (validées)

### Palier 2 — landscape, 40 générations (14 déc. 2026, validé)

```
go run ./examples/vocable examples/vocable/fr.bnf -t bonheur -c at-start -w examples/vocable/vocable_2k.txt -f landscape -g 40 -x 120 -o runs/vocable_land_g40d -p :8080 -e runs/vocable_land_g40d/run.json > debug_vocable_land_g40d.txt 2>&1
```

Validé sur les **trois** conditions réunies : ARNnc actifs (événements
immunitaires sur l'ensemble des 40 générations, tous mécanismes sollicités), 
mots réels exacts à `1,00` dès la génération 5 (`racine`, `prouver`, `efficace`, 
`amour`, `rouge`, `grand`…), et diversité préservée (`n = 20` constant, `5 à 19` 
mots distincts, écart-type jamais effondré). Observation : le régime dérive de 
bassin en bassin sans rien désirer — la contemplation, signature même du palier 2.

### Palier 2 bis — neologism, 40 générations (15 déc. 2026, validé)

```
go run ./examples/vocable examples/vocable/fr.bnf -t bonheur -c at-start -w examples/vocable/vocable_2k.txt -f neologism -g 40 -x 120 -o runs/vocable_neo_g40d -p :8080 -e runs/vocable_neo_g40d/run.json > debug_vocable_neo_g40d.txt 2>&1
```

Validé sur les **quatre** conditions : cascade active, créations
**non** attestées (`bablieue` → `banlieue`, `faciliïer` → `faciliter`,
distance 1, vérification croisée par `grep` : aucune occurrence retenue 
dans le corpus), score **jamais** égal à `1,00` (meilleur score plafonné à 
`0,888` — un `1,00` correspondrait à un mot réel et signerait un échec de 
la création), diversité maintenue (creux aux générations 25 à 27 résorbé dès 
la génération 28) et régularités morphologiques émergentes (`er@final`, `e@medial`). 
Le facteur d'écho `0,5` (plutôt que `0`) est validé expérimentalement : 
la correction vers le monde assurée par le *rung* `ncrna` reste viable, et une 
mutation adjacente devient le coup décisif.

### Palier 3 — vital, 40 générations (15 déc. 2026, validé)

```
go run ./examples/vocable examples/vocable/fr.bnf -t bonheur -c at-start -w examples/vocable/vocable_2k.txt -f vital -g 40 -x 120 -o runs/vocable_vital_g40d -p :8080 -e runs/vocable_vital_g40d/run.json > debug_vocable_vital_g40d.txt 2>&1
```

Validé sur les **quatre** conditions — et surtout sur la *signature du désir* : la lignée dominante crée au sein de la famille morphologique du nom absent (`hauteurr`, `hauteuer`, `çonàieur`, `bueur`, `weureux`, `geurhe` — toute la lignée porte `-eur`), sans jamais produire `bonheur` ni être attestée (meilleur score plafonné à `0,625 = 0,5 × 0,875` de survie `+ 0,5 × 0,375` d'affinité, verrou arithmétique exact). Contre-preuve par rapport au palier 2 bis établie : le régime *neologism* produisait des formes **neutres**, tandis que le régime *vital* produit des formes **orientées**.

## Recettes de vérification (`run.json`)

Trajectoire par génération (taille, meilleur score, mots distincts, meilleurs candidats) :

```
jq -r '[.[] | select(.type=="population") | .payload.generation as $g | .payload.rows | {g:$g, n:length, best:(map(.fitness)|max), words:([.[].phenotype]|unique|length), top:([.[]|{p:.phenotype,f:.fitness}]|sort_by(-.f)[0:5]|map(.p+"="+(.f|tostring[0:5]))|join(","))}] | sort_by(.g) | .[] | "gen \(.g) n=\(.n) best=\(.best) distinct=\(.words) | \(.top)"' runs/<RUN>/run.json
```

Cascade immunitaire (active si le nombre d'événements correspond au nombre de générations) :

```
jq -r '[.[] | select(.type=="immune") | .payload] | "events=\(length) active=\(map(select(.active))|length) ncrna=\([.[]|.notable[]?|select(.mechanism=="ncrna")]|length) enzymes>0=\([.[]|select(.enzymes>0)]|length)"' runs/<RUN>/run.json
```

Attestation d'un phénotype face au corpus (`0` = création, absent du corpus de référence) :

```
grep -c "^<mot> " examples/vocable/vocable_2k.txt
```

## Reproductibilité

Le pilote est déterministe par graine (`cfg.Seed`) : une exécution identique reproduit la même trajectoire. Les corpus `vocable.txt` (~150 mots) et `vocable_2k.txt` (~2 600 mots) sont fournis dans le dossier, avec la règle d'hygiène de cible inscrite en tête (le nom du désir n'y figure pas).
