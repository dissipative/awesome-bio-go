# AUDIT_LOG.md

Log ad hoc discovery scans and candidate reviews here.

## Search log

- 2026-02-02 — Initial audit: Baseline refresh of list.
- 2026-02-02 — Sources: GitHub, Bioinformatics/PMC, pkg.go.dev, ecosyste.ms, Mendeley. Queries: Go bioinformatics scan.
- 2026-12-22 — Sources: GitHub search and topics, Europe PMC, arXiv, OpenAlex, Crossref, pkg.go.dev, web search,
  Awesome-Bioinformatics, awesome-biology. Queries: language:Go with bioinformatics, genomics, metagenomics, proteomics,
  sequencing, sequence analysis, VCF, BAM, FASTA, FASTQ, phylogenetics, taxonomy; "written in Go", "implemented in Go",
  "Golang", "Go programming language".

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
Decision: Review  
Notes: Finds unique genomic regions. One citation below the threshold for the main paper.

### dsRNAmax (sfletc/dsRNAmax)

Source: GitHub, OpenAlex  
Stars: 5  
Citations: 16 (OpenAlex)  
Last activity: Last commit and v1.1.15-beta.1 on 2026-06-13  
Decision: Review  
Notes: dsRNA design; paper in 2025, but the repository dates from 2021, so "early" is doubtful.

### Crypt4GH (neicnordic/crypt4gh)

Source: GitHub, OpenAlex  
Stars: 9  
Citations: 26 (OpenAlex) for the file format  
Last activity: Last commit 2026-12-18; v1.16.0 on 2026-09-30  
Decision: Review  
Notes: Go implementation of the GA4GH format; the citations belong to the standard, not to this tool.

### GNverifier (gnames/gnverifier)

Source: GitHub, Europe PMC  
Stars: 41  
Citations: No paper  
Last activity: Last commit and v1.3.11 on 2026-12-16  
Decision: Review  
Notes: Verifies scientific names; established, but no citation signal.

### Poly (bebop/poly)

Source: GitHub, Awesome-Bioinformatics, Europe PMC  
Stars: 739  
Citations: No paper found  
Last activity: Last commit 2026-07-31; v0.31.2 on 2024-10-21  
Decision: Review  
Notes: Synthetic biology library; many stars, but no citation signal.

### Funnel (calypr/funnel)

Source: GitHub, Europe PMC  
Stars: 144  
Citations: No paper for the tool found  
Last activity: Last commit 2026-11-30  
Decision: Review  
Notes: GA4GH task execution server; established, but no citation signal.

### PhyGeo (js-arias/phygeo)

Source: GitHub, Europe PMC  
Stars: 6  
Citations: 13 (OpenAlex)  
Last activity: Last commit 2026-09-15; v0.4.0 on 2025-03-13  
Decision: Review  
Notes: Phylogenetic biogeography; paper in 2024, so "early" is doubtful.

### BioBTree (tamerh/biobtree)

Source: GitHub, OpenAlex  
Stars: 21  
Citations: 4 (OpenAlex) for the 2019 paper  
Last activity: Last commit and v2.20.11 on 2026-12-12  
Decision: Review  
Notes: Biomedical graph database; low signal and much Python code beside Go.

### Gungnir (HKU-BAL/Gungnir)

Source: GitHub, OpenAlex  
Stars: 13  
Citations: 5 (OpenAlex)  
Last activity: Last commit 2026-03-02  
Decision: Review  
Notes: Codec for DNA data storage; new, but the bioinformatics fit is doubtful.

### vcfilt (Kpmurshid/vcfilt)

Source: GitHub, Europe PMC  
Stars: 8  
Citations: 0 (Europe PMC)  
Last activity: Last commit 2026-04-18; v1.1.0 on 2026-04-11  
Decision: Review  
Notes: New VCF filter with a preprint; developed for two weeks only.

### faqt (martinghunt/faqt)

Source: GitHub, pkg.go.dev  
Stars: 0  
Citations: None  
Last activity: Last commit and v0.14.1 on 2026-12-07  
Decision: Review  
Notes: New sequence toolkit, created in 2026-03; no external signal yet.

### elPrep (ExaScience/elprep)

Source: GitHub, OpenAlex  
Stars: 293  
Citations: 28 (OpenAlex)  
Last activity: Last push 2023-06-02  
Decision: Reject  
Notes: Inactive for more than 12 months.

### biogo/hts (biogo/hts)

Source: GitHub  
Stars: 132  
Citations: Not checked  
Last activity: Last commit 2024-03-29  
Decision: Reject  
Notes: Inactive for more than 12 months.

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
