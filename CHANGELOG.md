# CHANGELOG — evoCell

## v0.2.0 (13 décembre 2026) — Mémoire de toxicité, granularité dynamique, vrai filterOnMotif

Hybridation evoGo v1.4.7 (contrats `IAcquiredImmunityReporter`, `ICellularFragmentSource`).

### Granularité dynamique (n ∈ 1..MaxMotifSpan)
- `MaxMotifSpan = 3` : le noyau observe les n-grams de tous les spans 1..3 ;
  `Consolidate` élit, par classe de position, le plus long span qui garde sa
  preuve — la granularité suit la régularité réelle du monde, jamais un n fixé.
- Drapeau `-n` (validation à granularité variable) : `NewNucleusGrammaticalWithSpan`
  (plafond d'observation `maxSpan`, repli honnête sur `MaxMotifSpan` si span < 1),
  `NewDifferentiationFactoryWithMaxSpan`, champ hôte `Config.MaxMotifSpan`
  (0/négatif → défaut compilé), routage dans l'adaptateur.
- Au passage : `NewNucleusFor` construisait le noyau PAR LITTÉRAL (maps
  d'apprentissage nil, plafond nul) — rerouté par le constructeur.

### Mémoire de toxicité (feedback hôte → tissu)
- `FailureReportMsg` (Space → membrane → cellule → noyau, même chemin que la
  perception) ; `Hook.ReportRepairOutcome(zone, motif, kept)` avec routage zonal ;
  durcissement `LazyHook` (transfert des contrats acquis à travers le décorateur).
- `RegisterFailure` (rachat au succès), `OnGeneration` (rémission temporelle),
  `isToxic` ; `ToxicThreshold = 3`, `ToxicRemissionGens = 3`.
- `LearnedProfile` FILTRE à l'export : motif toxique retiré, support recalculé
  sur les survivants, silence honnête si tous toxiques.
- Validé en conditions réelles (`world_toxic.txt`) : retrait du profil, fenêtre
  de rémission au tour près, retour par rémission ou rachat.

### Vrai filterOnMotif (alignement perceptuel)
- Un fragment de collection n'est absorbé que s'il partage ≥1 motif avec le
  profil consolidé du noyau ; fragments HGT (profil vide) : pass-through ;
  zone sans connaissance : pas de licence à refuser.
- Refus « toxic lineage » dans `CanAbsorb` (tout motif du fragment marqué
  toxique → refus).
- Cas GLOSS de `Refine` corrigé : le gloss est un NOM DE CATÉGORIE, le filtre
  honnête d'un noyau glossé est `filterOnTerminals`.
- Branchement réparé : `CanAbsorb` n'était jamais appelé sur le chemin
  d'absorption (promis depuis v0.1.0) — le filtre dual est câblé dans
  `AbsorbVerdict` (verdict immunitaire nécessaire, pas suffisant ; cellule
  totipotente : intègre toujours).

### Fragments cellulaires (contrats v1.4.7 d'evoGo)
- `CellularFragments()` sur `Hook` et `LazyHook` : lecture par zone des motifs
  sains (exportés) et toxiques (retirés), même récolte snapshot que
  `AcquiredProfiles`, ordre déterministe. `IToxicNucleus.ToxicMotifs()` au
  noyau.

### Pilote d'hybridation (examples/hybridization)
- `-n 1..3` : plafond de granularité (validation à n variable).
- `-p ':8080'` : sert le web UI d'evoGo (SSE + relecture), porte d'attente en
  fin de run (console inchangée sans -p).
- `os.MkdirAll` fatal avant les exports (l'échec silencieux de `os.Create`
  perdait le pool).

### go.mod
- `require github.com/svarin92/evoGo v1.4.7`. Le `replace` local de
  développement est RETIRÉ au moment de la publication (v1.4.7 d'evoGo doit
  être poussée et taguée en premier).

## v0.1.0 (2026) — Module cellulaire initial
- Cellules acteurs, membranes (porosité annelée, verdict immunitaire), tissu,
- zoning grammatical depuis la table de symboles de l'hôte, réinjection
  Harvest → Deposit, observateur console/pool.csv/tissue.dot.
