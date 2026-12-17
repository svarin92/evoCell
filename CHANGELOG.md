# CHANGELOG — evoCell

## v0.2.0 (13 décembre 2026) — Mémoire de toxicité, granularité dynamique, vrai `filterOnMotif`

Hybridation `evoGo v1.4.7` (contrats `IAcquiredImmunityReporter`, `ICellularFragmentSource`).

### Granularité dynamique (n ∈ 1..MaxMotifSpan)
- `MaxMotifSpan = 3` : le noyau observe les *n*-grammes sur tous les *spans* de `1` à `3` ; `Consolidate` élit, par classe de position, le plus long *span* qui conserve sa preuve — la granularité suit la régularité réelle du monde, jamais un `n` figé.
- Drapeau `-n` (validation à granularité variable) : `NewNucleusGrammaticalWithSpan` (plafond d'observation `maxSpan`, repli explicite sur `MaxMotifSpan` si *span* inférieur à 1), `NewDifferentiationFactoryWithMaxSpan`, champ hôte `Config.MaxMotifSpan` (0 ou négatif → défaut compilé), routage dans l'adaptateur.
- Au passage : `NewNucleusFor` construisait le noyau directement par littéral (*maps* d'apprentissage à `nil`, plafond nul) — rerouté vers le constructeur.

### Mémoire de toxicité (rétroaction hôte → tissu)
- `FailureReportMsg` (Space → membrane → cellule → noyau, même chemin que la perception) ; `Hook.ReportRepairOutcome(zone, motif, kept)` avec routage zonal ; durcissement de `LazyHook` (transfert des contrats acquis à travers le décorateur).
- `RegisterFailure` (rachat au succès), `OnGeneration` (rémission temporelle), `isToxic` ; `ToxicThreshold = 3`, `ToxicRemissionGens = 3`.
- `LearnedProfile` FILTRÉ à l'export : motif toxique retiré, support recalculé sur les survivants, sortie vide assumée si tous les motifs sont toxiques.
- Validé en conditions réelles (`world_toxic.txt`) : retrait du profil, fenêtre de rémission au tour près, retour par rémission ou par rachat.

### Vrai `filterOnMotif` (alignement perceptuel)
- Un fragment de collection n'est absorbé que s'il partage au moins un motif avec le profil consolidé du noyau ; fragments HGT (profil vide) : passage direct (*pass-through*) ; zone sans connaissance : pas de légitimité à refuser.
- Refus de lignée toxique (« toxic lineage ») dans `CanAbsorb` (tout motif du fragment marqué toxique entraîne un refus).
- Cas GLOSS de `Refine` corrigé : le gloss étant un NOM DE CATÉGORIE, le filtre pertinent pour un noyau glossé est `filterOnTerminals`.
- Branchement réparé : `CanAbsorb` n'était jamais appelé sur le chemin d'absorption (promis depuis la v0.1.0) — le filtre dual est désormais câblé dans `AbsorbVerdict` (verdict immunitaire nécessaire mais non suffisant ; cellule totipotente : intègre toujours).

### Fragments cellulaires (contrats `v1.4.7` d'`evoGo`)
- `CellularFragments()` sur `Hook` et `LazyHook` : lecture par zone des motifs sains (exportés) et toxiques (retirés), même snapshot que `AcquiredProfiles`, ordre déterministe ; `IToxicNucleus.ToxicMotifs()` côté noyau.

### Pilote d'hybridation (`examples/hybridization`)
- `-n 1..3` : plafond de granularité (validation à `n` variable).
- `-p ':8080'` : sert l'interface web d'`evoGo` (SSE et relecture), avec maintien en attente en fin d'exécution ; comportement console inchangé sans `-p`.
- Erreur fatale sur `os.MkdirAll` avant les exports (l'échec silencieux de `os.Create` entraînait la perte du pool).

### go.mod
- `require github.com/svarin92/evoGo v1.4.7`. La directive locale `replace` de
  développement est RETIRÉE au moment de la publication (evoGo v1.4.7 doit
  être poussée et taguée au préalable).

## v0.1.0 (2026) — Module cellulaire initial
- Acteurs cellulaires, membranes (porosité annelée, verdict immunitaire), tissu ;
- zoning grammatical depuis la table de symboles de l'hôte, réinjection (Harvest → Deposit), observateur (`console`, `pool.csv`, `tissue.dot`).
