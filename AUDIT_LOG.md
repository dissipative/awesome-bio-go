# AUDIT_LOG.md

Log ad hoc discovery scans and candidate reviews here.

## Search log

- 2026-02-02 — Initial audit: Baseline refresh of list.
- 2026-02-02 — Sources: GitHub, Bioinformatics/PMC, pkg.go.dev, ecosyste.ms, Mendeley. Queries: Go bioinformatics scan.
- 2026-12-22 — Sources: GitHub search and topics, Europe PMC, arXiv, OpenAlex, Crossref, pkg.go.dev, web search,
  Awesome-Bioinformatics, awesome-biology. Queries: language:Go with bioinformatics, genomics, metagenomics, proteomics,
  sequencing, sequence analysis, VCF, BAM, FASTA, FASTQ, phylogenetics, taxonomy; "written in Go", "implemented in Go",
  "Golang", "Go programming language".
- 2026-12-22 (second run) — Sources: GitHub search and topics, Europe PMC, arXiv, OpenAlex, Crossref, JOSS, pkg.go.dev,
  web search, Awesome-Bioinformatics, awesome-biology. Queries: as above, plus genome, DNA, RNA, protein, single-cell,
  nanopore, k-mer, GWAS, DICOM, mass spectrometry, metagenome, minhash, GA4GH, synthetic biology, and the JOSS list of
  papers in Go. The new triage criteria apply.
- 2026-12-26 — Sources: GitHub search and topics, Europe PMC, bioRxiv, medRxiv, arXiv, OpenAlex, JOSS, pkg.go.dev, web
  search, Awesome-Bioinformatics, awesome-biology. Queries: as above, for new repositories and publications, plus a
  review of papers since 2010 whose full text names Go or Golang.
- 2027-01-02 — Sources: GitHub search and topics, Europe PMC, arXiv, OpenAlex, JOSS, pkg.go.dev, web search,
  Awesome-Bioinformatics, awesome-biology. Queries: as above, for new repositories and publications, plus a review of the
  direct dependencies in the `go.mod` files of the listed tools.

## Archive reviews

### 2026-12-22

The archive rule changed from 12 months to 3 years without activity, plus a check for signs of use.

- Kept, last activity less than 3 years ago: SciPipe, bíogo, Gonetics, unikmer, smoove, vcfgo, goleft, countminsketch.
- Kept as stable, with a sign of use:
  - bwt: SeqKit depends on it.
  - samql: 3 works from 2025 and 2026 cite its paper (OpenAlex).
  - excord: a paper from 2024-12-31 uses it (PMC11686911).
- Archived, no sign of use found: Reflow, Grail Bioinformatics tools, gTaxon, Gotranseq, bcf, bget.
  - Sources: Europe PMC, pkg.go.dev, GitHub code search, GitHub issues.

## Candidate tracking

### Gonomics (vertgenlab/gonomics)

Source: GitHub, Bioinformatics, pkg.go.dev, Mendeley  
Stars: 86  
Citations: 2 (Mendeley)  
Last activity: Latest tagged module published 2024-05-01  
Decision: Add  
Notes: Genomics tools + library; activity needs commit check.

### gofasta (virus-evolution/gofasta)

Source: GitHub, PMC, pkg.go.dev  
Stars: 37  
Citations: Unknown  
Last activity: Latest tagged module published 2023-08-10  
Decision: Add  
Notes: Genomic epidemiology toolkit; citation count needed.

### gotree (evolbioinfo/gotree)

Source: GitHub, ecosyste.ms, pkg.go.dev  
Stars: 132  
Citations: Unknown  
Last activity: Updated 2025-11-30; latest tagged module published 2025-12-11  
Decision: Add  
Notes: Phylogenetic tree toolkit.

### goalign (evolbioinfo/goalign)

Source: GitHub, pkg.go.dev  
Stars: 88  
Citations: Unknown  
Last activity: Latest tagged module published 2025-07-18  
Decision: Add  
Notes: Multiple sequence alignment toolkit; citation count needed.

### LexicMap (shenwei356/LexicMap)

Source: GitHub, Crossref, OpenAlex  
Stars: 227  
Citations: 26 (OpenAlex)  
Last activity: Last commit 2026-12-16; v0.10.1 on 2026-11-17  
Decision: Add  
Notes: Sequence alignment against millions of prokaryotic genomes; paper in 2025.

### GROOT (will-rowe/groot)

Source: GitHub, Europe PMC, OpenAlex  
Stars: 66  
Citations: 80 (OpenAlex)  
Last activity: Last commit 2026-09-15; last tag 1.1.2 on 2020-05-11  
Decision: Add  
Notes: Resistome profiler for metagenomes; development resumed in 2026.

### GNparser (gnames/gnparser)

Source: GitHub, OpenAlex  
Stars: 58  
Citations: 26 (OpenAlex)  
Last activity: Last commit and v1.15.3 on 2026-12-03  
Decision: Add  
Notes: Scientific name parser. The 2017 paper describes the earlier Scala version; the README cites it.

### CAMUS (jsdoublel/camus)

Source: GitHub, Crossref, OpenAlex  
Stars: 11  
Citations: 8 (OpenAlex)  
Last activity: Last commit 2026-10-08; v1.0.2 on 2026-09-15  
Decision: Add  
Notes: Early. Phylogenetic network inference; paper in 2026.

### atb-cli (AllTheBacteria/atb-cli)

Source: GitHub  
Stars: 37  
Citations: None for the tool  
Last activity: Last commit and v0.22.1 on 2026-09-02  
Decision: Add  
Notes: Early. Created in 2026-04; client for the AllTheBacteria database.

### Fur (EvolBioInf/fur)

Source: GitHub, OpenAlex, Europe PMC  
Stars: 33  
Citations: 19 (OpenAlex) for the 2021 paper, 5 for the 2024 paper  
Last activity: Last commit 2026-12-15; v4.4 on 2026-09-29  
Decision: Add (2026-12-22)  
Notes: Finds unique genomic regions. Signals: two peer-reviewed papers about the tool and 33 stars.

### dsRNAmax (sfletc/dsRNAmax)

Source: GitHub, OpenAlex  
Stars: 5  
Citations: 16 (OpenAlex)  
Last activity: Last commit and v1.1.15-beta.1 on 2026-06-13  
Decision: Add (2026-12-22)  
Notes: dsRNA design. Signal: a peer-reviewed paper about the tool (2025). No "early" note, the repository dates from
2021.

### Crypt4GH (neicnordic/crypt4gh)

Source: GitHub, OpenAlex  
Stars: 9  
Citations: 26 (OpenAlex) for the file format  
Last activity: Last commit 2026-12-18; v1.16.0 on 2026-09-30  
Decision: Reject (2026-12-22)  
Notes: Go implementation of the GA4GH format. The paper describes the format, not this tool, and it has 9 stars.

### GNverifier (gnames/gnverifier)

Source: GitHub, Europe PMC  
Stars: 41  
Citations: No paper  
Last activity: Last commit and v1.3.11 on 2026-12-16  
Decision: Add (2026-12-22)  
Notes: Verifies scientific names. Signal: 41 stars.

### Poly (bebop/poly)

Source: GitHub, Awesome-Bioinformatics, Europe PMC  
Stars: 739  
Citations: No paper found  
Last activity: Last commit 2026-07-31; v0.31.2 on 2024-10-21  
Decision: Add (2026-12-22)  
Notes: Synthetic biology library. Signal: 739 stars. No "early" note, the repository dates from 2020.

### Funnel (calypr/funnel)

Source: GitHub, Europe PMC  
Stars: 144  
Citations: No paper for the tool found  
Last activity: Last commit 2026-11-30  
Decision: Add (2026-12-22)  
Notes: GA4GH task execution server. Signal: 144 stars.

### PhyGeo (js-arias/phygeo)

Source: GitHub, Europe PMC  
Stars: 6  
Citations: 13 (OpenAlex)  
Last activity: Last commit 2026-09-15; v0.4.0 on 2025-03-13  
Decision: Add (2026-12-22)  
Notes: Phylogenetic biogeography. Signal: a peer-reviewed paper (2024) whose abstract names PhyGeo as the
implementation.

### BioBTree (tamerh/biobtree)

Source: GitHub, OpenAlex  
Stars: 21  
Citations: 4 (OpenAlex) for the 2019 paper  
Last activity: Last commit and v2.20.11 on 2026-12-12  
Decision: Reject (2026-12-22)  
Notes: Biomedical graph database. About 60,000 lines of Python beside about 92,000 lines of Go without generated code.

### Gungnir (HKU-BAL/Gungnir)

Source: GitHub, OpenAlex  
Stars: 13  
Citations: 5 (OpenAlex)  
Last activity: Last commit 2026-03-02  
Decision: Reject (2026-12-22)  
Notes: Codec that stores digital data in DNA. It has a peer-reviewed paper, but no clear bioinformatics purpose.

### vcfilt (Kpmurshid/vcfilt)

Source: GitHub, Europe PMC  
Stars: 8  
Citations: 0 (Europe PMC)  
Last activity: Last commit 2026-04-18; v1.1.0 on 2026-04-11  
Decision: Reject (2026-12-22)  
Notes: New VCF filter. It has only a preprint and 8 stars.

### faqt (martinghunt/faqt)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: None  
Last activity: Last commit and v0.14.1 on 2026-12-07  
Decision: Reject (2026-12-22)  
Notes: New sequence toolkit, created in 2026-03. No paper and no stars.

### elPrep (ExaScience/elprep)

Source: GitHub, OpenAlex  
Stars: 293  
Citations: 28 (OpenAlex)  
Last activity: Last push 2023-06-02  
Decision: Reject  
Notes: Inactive for more than 12 months.

### biogo/hts (biogo/hts)

Source: GitHub, Crossref, OpenAlex  
Stars: 132  
Citations: 4 (OpenAlex, Crossref)  
Last activity: Last commit and v1.4.5 on 2024-03-28  
Decision: Add (2026-12-27)  
Notes: SAM and BAM library. Rejected before for 12 months without activity. The limit is now 3 years for a library that
a tool on this list depends on. 11 listed tools depend on this one, for example SeqKit, gofasta, and vcfanno. Signals: a
peer-reviewed JOSS paper (2017) and 132 stars.

### Bartender (Martini-Force-Field-Initiative/Bartender)

Source: GitHub, OpenAlex  
Stars: 29  
Citations: 29 (OpenAlex)  
Last activity: Last push 2025-07-20  
Decision: Reject  
Notes: Inactive for more than 12 months.

### czid-cli (chanzuckerberg/czid-cli)

Source: GitHub  
Stars: 23  
Citations: Not checked  
Last activity: Last commit 2024-07-22; v6.0.0 on 2024-06-13  
Decision: Reject  
Notes: Inactive for more than 12 months.

### sfgwas (hhcho/sfgwas)

Source: pkg.go.dev, Europe PMC  
Stars: Unknown  
Citations: 25 (Europe PMC)  
Last activity: Last commit 2025-03-19  
Decision: Reject  
Notes: Inactive for more than 12 months.

### rush (shenwei356/rush)

Source: GitHub, Europe PMC  
Stars: 1140  
Citations: None found  
Last activity: Last commit 2026-11-27  
Decision: Reject  
Notes: General-purpose job runner; no specific bioinformatics purpose.

### Arvados (arvados/arvados)

Source: GitHub, OpenAlex  
Stars: 425  
Citations: 6 (OpenAlex)  
Last activity: Last commit 2026-10-02; 3.2.1 on 2026-03-02  
Decision: Reject  
Notes: Low citation signal; large parts are in Ruby and TypeScript.

### DVID (janelia-flyem/dvid)

Source: GitHub, OpenAlex, Crossref  
Stars: 204  
Citations: 37 (OpenAlex), 34 (Crossref)  
Last activity: Last commit 2026-12-22  
Decision: Add (2026-12-22)  
Notes: Data service for connectomics images and segmentations; paper in 2019.

### Blini (fluhus/blini)

Source: JOSS, GitHub, Crossref  
Stars: 3  
Citations: 0 (OpenAlex, Crossref)  
Last activity: Last commit 2026-12-18; v2.0.1 on 2026-10-05  
Decision: Add (2026-12-22)  
Notes: Early. Sequence search and dereplication. Signal: a peer-reviewed JOSS paper (2026).

### biostuff (fluhus/biostuff)

Source: GitHub, Europe PMC, OpenAlex, pkg.go.dev  
Stars: 8  
Citations: No paper  
Last activity: Last commit and v1.5.0 on 2026-10-21  
Decision: Add (2026-12-27)  
Notes: Library with parsers, alignment, and Mash distance. Signal: Blini, a tool on this list, depends on it in its
`go.mod`. No "early" note, the repository dates from 2014.

### irelate (brentp/irelate)

Source: GitHub, pkg.go.dev  
Stars: 46  
Citations: No paper  
Last activity: Last commit and v0.0.2 on 2026-06-16  
Decision: Add (2026-12-22)  
Notes: Streaming relation of genomic intervals. Signal: 46 stars.

### DnaDesign (Koeng101/dnadesign)

Source: GitHub, pkg.go.dev  
Stars: 39  
Citations: No paper  
Last activity: Last commit 2026-10-01  
Decision: Add (2026-12-22)  
Notes: Started as a fork of Poly in 2023, with its own development since then. Signal: 39 stars.

### wfa (shenwei356/wfa)

Source: GitHub  
Stars: 33  
Citations: No paper for the tool  
Last activity: Last commit 2026-11-04  
Decision: Add (2026-12-22)  
Notes: Early. Wavefront alignment. Signal: 33 stars. The cited WFA paper describes the algorithm, not this tool.

### Shock (MG-RAST/Shock)

Source: GitHub, pkg.go.dev, OpenAlex  
Stars: 52  
Citations: 9 (OpenAlex)  
Last activity: Last commit 2026-12-22  
Decision: Reject (2026-12-22)  
Notes: General object store for scientific data; no specific bioinformatics purpose.

### dicomgraphics (fynelabs/dicomgraphics)

Source: GitHub  
Stars: 33  
Citations: No paper  
Last activity: Last commit 2026-10-17  
Decision: Reject (2026-12-22)  
Notes: Desktop viewer for medical images; no clear bioinformatics purpose.

### axon (emer/axon)

Source: GitHub  
Stars: 40  
Citations: Not checked  
Last activity: Last commit and v2.0.22 on 2026-12-22  
Decision: Reject (2026-12-22)  
Notes: Neural network model for cognitive neuroscience; no clear bioinformatics purpose.

### paired-kmers (quwubin/paired-kmers)

Source: GitHub, pkg.go.dev, OpenAlex  
Stars: 16  
Citations: No paper found  
Last activity: Last commit 2026-05-26  
Decision: Reject (2026-12-22)  
Notes: Finds conserved regions in diverse genomes. No paper and fewer than 30 stars.

### mzRecal (524D/mzRecal)

Source: Europe PMC, GitHub  
Stars: 9  
Citations: 2 (OpenAlex)  
Last activity: Last push 2024-06-04  
Decision: Reject (2026-12-22)  
Notes: Inactive for more than 12 months.

### COSIGT (davidebolo1993/cosigt)

Source: Europe PMC, GitHub  
Stars: 42  
Citations: Not checked  
Last activity: Last push 2026-11-16  
Decision: Reject (2026-12-22)  
Notes: Pangenome genotyper; the main language is Python.

### OTTER (otterlab-bio/otter)

Source: Europe PMC, GitHub  
Stars: 4  
Citations: 0 (OpenAlex)  
Last activity: Last push 2026-12-22  
Decision: Reject (2026-12-22)  
Notes: Sequencing workflow in Go and Rust. It has only a preprint and 4 stars.

### MFEprimer (quwubin/MFEprimer-3.0)

Source: Europe PMC, GitHub, OpenAlex, Crossref  
Stars: 78  
Citations: 110 (OpenAlex)  
Last activity: Last commit 2025-09-03; v4.5.2 on 2026-10-15  
Decision: Reject (2026-12-27)  
Notes: Quality control of PCR primers, written in Go. Added on 2026-12-26, then removed: the repository holds only
binaries, and the triage criteria now require public source code.

### Enhlink (Grouumf/enhlinktools)

Source: Europe PMC, GitLab, Crossref, OpenAlex  
Stars: 1 (GitLab)  
Citations: 8 (OpenAlex), 9 (Crossref)  
Last activity: Last commit 2026-06-05  
Decision: Add (2026-12-26)  
Notes: Enhancer-promoter linkages from single-cell data. Signal: a peer-reviewed paper about the tool (2024). The
repository is on GitLab and is 93% Go. No "early" note, it dates from 2022.

### Neighbors (EvolBioInf/neighbors)

Source: GitHub, Europe PMC, OpenAlex  
Stars: 5  
Citations: 5 (OpenAlex)  
Last activity: Last commit 2026-12-24; 3.0 on 2026-09-22  
Decision: Add (2026-12-26)  
Notes: Finds target and neighbor genomes. Signal: a peer-reviewed paper (2024) that introduces the new Fur, Neighbors, and
Prim. No "early" note, the repository dates from 2022.

### Prim (EvolBioInf/prim)

Source: GitHub, Europe PMC, OpenAlex  
Stars: 0  
Citations: 5 (OpenAlex)  
Last activity: Last commit 2026-12-17; v0.2 on 2023-12-12  
Decision: Add (2026-12-26)  
Notes: Designs and tests PCR primers. Signal: the same paper as Neighbors, with its own section on Prim. It calls primer3
and Blast. No "early" note, the repository dates from 2023.

### Stan (EvolBioInf/stan)

Source: GitHub, Europe PMC  
Stars: 0  
Citations: No paper about the tool  
Last activity: Last commit 2026-12-15; v1.0 on 2024-06-22  
Decision: Reject (2026-12-26)  
Notes: Simulates target and neighbor sequences. The 2024 paper uses it only to make test data.

### biobox (EvolBioInf/biobox)

Source: GitHub, Europe PMC  
Stars: 9  
Citations: No paper about the tool  
Last activity: Last commit 2026-12-15; v1.1 on 2024-12-12  
Decision: Reject (2026-12-26)  
Notes: Sequence analysis tools for a textbook. The 2024 paper only names it, and it has 9 stars.

### CAPASYDIS (RametteLab/CAPASYDIS)

Source: Europe PMC, GitHub, OpenAlex  
Stars: 0  
Citations: 0 (OpenAlex)  
Last activity: Last commit 2026-06-23; v1.0.1 on 2025-09-04  
Decision: Reject (2026-12-26)  
Notes: Maps of sequence space, with a peer-reviewed paper (2026). The repository holds the scripts of that study, with
about 180 KB of Go beside about 135 KB of R and more code in JavaScript.

### SARST2 (NYCU-10lab/sarst)

Source: Europe PMC, GitHub  
Stars: 17  
Citations: 0 (Europe PMC)  
Last activity: Last commit 2025-09-17  
Decision: Reject (2026-12-26)  
Notes: Protein structure alignment, with a peer-reviewed paper (2025). Inactive for more than 12 months.

### HEPRS (gersteinlab/HEPRS)

Source: Europe PMC, GitHub  
Stars: Not checked  
Citations: 2 (Europe PMC)  
Last activity: Last commit and v1.0.0 on 2025-07-13  
Decision: Reject (2026-12-26)  
Notes: Encrypted polygenic risk scores, with a peer-reviewed paper (2026). Inactive for more than 12 months.

### kAAmer (zorino/kaamer)

Source: Europe PMC, GitHub  
Stars: 11  
Citations: 8 (Europe PMC)  
Last activity: Last commit 2022-06-06; v0.6.0 on 2021-10-27  
Decision: Reject (2026-12-26)  
Notes: Protein database based on k-mers, with a peer-reviewed paper (2022). Inactive for more than 12 months.

### InvadeGo (RobertKofler/invadego)

Source: Europe PMC, GitHub  
Stars: 1  
Citations: 11 (Europe PMC)  
Last activity: Last commit on the default branch 2023-06-14; last push 2026-01-04  
Decision: Reject (2026-12-26)  
Notes: Simulates invasions of transposable elements. Inactive on the default branch for more than 12 months.

### dnacli (alexcritschristoph/dnacli)

Source: GitHub  
Stars: 18  
Citations: No paper found  
Last activity: Last commit and v0.9.2 on 2026-11-23  
Decision: Reject (2026-12-26)  
Notes: Terminal viewer for BAM and SAM, created in 2026-08. No paper and fewer than 30 stars.

### Pumbaa (lmtani/pumbaa)

Source: GitHub  
Stars: 22  
Citations: No paper found  
Last activity: Last push 2026-12-16  
Decision: Reject (2026-12-26)  
Notes: Client for the Cromwell workflow server. No paper and fewer than 30 stars.

### GenomEvo (YejunWang/GenomEvo)

Source: GitHub  
Stars: 9  
Citations: No paper, the README says "in preparation"  
Last activity: Last commit and V2.0 on 2026-07-24  
Decision: Reject (2026-12-26)  
Notes: Pipeline for bacterial genome evolution in Python and Go. No paper and fewer than 30 stars.

### PTRA (ExaScience/ptra)

Source: Europe PMC, GitHub  
Stars: 9  
Citations: 8 (Europe PMC)  
Last activity: Last commit and v.1.0.0 on 2026-03-26  
Decision: Reject (2026-12-26)  
Notes: Analyzes medical event histories of patients, with a peer-reviewed paper (2023). Health informatics, no clear
bioinformatics purpose.

### CloudForest (ryanbressler/CloudForest)

Source: Europe PMC, GitHub  
Stars: 749  
Citations: 2 (Europe PMC)  
Last activity: Last commit 2022-02-04  
Decision: Reject (2026-12-26)  
Notes: Random forests for biological data, with a peer-reviewed paper (2015). Inactive for more than 12 months.

### HULK (will-rowe/hulk)

Source: Europe PMC, GitHub  
Stars: 56  
Citations: 16 (Europe PMC)  
Last activity: Last commit 2023-05-25; 1.0.0 on 2019-07-15  
Decision: Reject (2026-12-26)  
Notes: Histogram sketching of microbiome data, with a peer-reviewed paper (2019). Inactive for more than 12 months.

### bix (brentp/bix)

Source: GitHub, pkg.go.dev  
Stars: 10  
Citations: No paper about the tool  
Last activity: Last commit 2026-11-12  
Decision: Add (2027-01-02)  
Notes: Tabix reader. Signal: vcfanno and irelate, tools on this list, depend on it in their `go.mod`. No "early" note,
the repository dates from 2015.

### bgzip (shenwei356/bgzip)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: No paper about the tool  
Last activity: Last commit and v0.1.1 on 2026-12-15  
Decision: Add (2027-01-02)  
Notes: Early. Created in 2026-12. Reads and writes BGZF. Signal: bio, a library on this list, depends on it in its
`go.mod` and imports it.

### lexichash (shenwei356/lexichash)

Source: GitHub, pkg.go.dev  
Stars: 7  
Citations: No paper about the tool  
Last activity: Last commit and v0.7.2 on 2026-11-08  
Decision: Add (2027-01-02)  
Notes: Signal: LexicMap, a tool on this list, depends on it in its `go.mod`. The LexicHash paper describes the method,
not this library. No "early" note, the repository dates from 2023.

### timetree (js-arias/timetree)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: No paper about the tool  
Last activity: Last commit 2026-11-04  
Decision: Add (2027-01-02)  
Notes: Time-calibrated phylogenetic trees. Signal: PhyGeo, a tool on this list, depends on it in its `go.mod`. No
"early" note, the repository dates from 2022.

### ranges (js-arias/ranges)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: No paper about the tool  
Last activity: Last commit 2025-05-23  
Decision: Add (2027-01-02)  
Notes: Distribution ranges of species. Signal: PhyGeo, a tool on this list, depends on it in its `go.mod`. The limit
of 3 years for libraries applies. No "early" note, the repository dates from 2022.

### store (biogo/store)

Source: GitHub, pkg.go.dev  
Stars: 39  
Citations: Not checked  
Last activity: Last commit 2020-11-21  
Decision: Reject (2027-01-02)  
Notes: Library that a listed tool depends on (bíogo, goleft), but inactive for more than 3 years.

### graph (biogo/graph)

Source: GitHub, pkg.go.dev  
Stars: 4  
Citations: Not checked  
Last activity: Last commit 2015-03-17  
Decision: Reject (2027-01-02)  
Notes: Library that a listed tool depends on (bíogo), but inactive for more than 3 years.

### nthash (will-rowe/nthash)

Source: GitHub, pkg.go.dev  
Stars: 20  
Citations: Not checked  
Last activity: Last commit and v0.4.0 on 2021-09-16  
Decision: Reject (2027-01-02)  
Notes: Library that a listed tool depends on (GROOT, bio, unikmer), but inactive for more than 3 years.

### gfa (will-rowe/gfa)

Source: GitHub, pkg.go.dev  
Stars: 6  
Citations: Not checked  
Last activity: Last commit 2019-05-02  
Decision: Reject (2027-01-02)  
Notes: Library that a listed tool depends on (GROOT), but inactive for more than 3 years.

### faidx (brentp/faidx)

Source: GitHub, pkg.go.dev  
Stars: 3  
Citations: Not checked  
Last activity: Last commit 2020-03-01  
Decision: Reject (2027-01-02)  
Notes: Library that a listed tool depends on (goleft, smoove), but inactive for more than 3 years.

### unik (shenwei356/unik)

Source: GitHub, pkg.go.dev  
Stars: 7  
Citations: Not checked  
Last activity: Last commit 2022-06-15  
Decision: Reject (2027-01-02)  
Notes: Library that a listed tool depends on (KMCP, unikmer), but inactive for more than 3 years.

### kmers (shenwei356/kmers)

Source: GitHub, pkg.go.dev  
Stars: 9  
Citations: Not checked  
Last activity: Last commit 2023-11-14  
Decision: Reject (2027-01-02)  
Notes: Library that a listed tool depends on (LexicMap, bio, unikmer), but inactive for more than 3 years.

### sus (EvolBioInf/sus)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: Not checked  
Last activity: Last commit 2023-03-20  
Decision: Reject (2027-01-02)  
Notes: Library that a listed tool depends on (Fur), but inactive for more than 3 years.

### fasta (EvolBioInf/fasta)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: Not checked  
Last activity: Last commit 2025-11-21  
Decision: Reject (2027-01-02)  
Notes: FASTA library. Fur and Prim depend on it. It has no license, so readers cannot reuse the code in their own
development.

### nwk (EvolBioInf/nwk)

Source: GitHub, pkg.go.dev  
Stars: 2  
Citations: Not checked  
Last activity: Last commit 2026-12-15  
Decision: Reject (2027-01-02)  
Notes: Newick library. Neighbors depends on it. It has no license, so readers cannot reuse the code in their own
development.

### esa (EvolBioInf/esa)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: Not checked  
Last activity: Last commit 2026-12-24  
Decision: Reject (2027-01-02)  
Notes: Enhanced suffix array. Fur depends on it. It has no license, so readers cannot reuse the code in their own
development.

### chr (IvanTsers/chr)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: Not checked  
Last activity: Last commit 2026-03-05  
Decision: Reject (2027-01-02)  
Notes: Search of common homologous regions. Fur depends on it. It has no license, so readers cannot reuse the code in
their own development.

### gnabbr (gnames/gnabbr)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: No paper about the tool  
Last activity: Last commit and v0.0.2 on 2026-12-17  
Decision: Reject (2027-01-02)  
Notes: Expands abbreviated genus names. GNfinder depends on it, but the README says "early development", and it needs
the GNames service.

### GBIFer (js-arias/gbifer)

Source: GitHub, pkg.go.dev  
Stars: 1  
Citations: No paper about the tool  
Last activity: Last commit 2025-06-12  
Decision: Reject (2027-01-02)  
Notes: Command-line tool for GBIF occurrence tables. Inactive for more than 12 months. The dependency signal is only
for libraries.

### bíogo/ncbi (biogo/ncbi)

Source: JOSS, GitHub  
Stars: 22  
Citations: Not checked  
Last activity: Last commit 2021-06-27  
Decision: Reject (2027-01-02)  
Notes: Interfaces to NCBI services, with a JOSS paper (2017). Inactive for more than 3 years.

### simillate (tseemann/simillate)

Source: GitHub  
Stars: 0  
Citations: No paper found  
Last activity: Last commit 2027-01-02  
Decision: Reject (2027-01-02)  
Notes: Simulates Illumina reads, created on 2027-01-01. No paper and fewer than 30 stars.

### wedge (famiji/wedge)

Source: GitHub  
Stars: 0  
Citations: No paper found  
Last activity: Last commit 2027-01-02; v0.4.1 on 2026-12-31  
Decision: Reject (2027-01-02)  
Notes: Finds bacterial insertion sequences, created on 2026-12-30. No paper and fewer than 30 stars.

### thaw (famiji/thaw)

Source: GitHub  
Stars: 0  
Citations: No paper found  
Last activity: Last commit 2027-01-02; v0.3.0 on 2026-12-31  
Decision: Reject (2027-01-02)  
Notes: Finds integrative elements in bacterial genomes, created on 2026-12-31. No paper and fewer than 30 stars.

### winbbi (noesisthink/winbbi)

Source: GitHub  
Stars: 8  
Citations: No paper found  
Last activity: Last commit 2026-04-21  
Decision: Reject (2027-01-02)  
Notes: BigWig reader for Windows. No paper and fewer than 30 stars.
