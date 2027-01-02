# Awesome Bioinformatics Software in Go

There are several reasons why there isn't as much software written in Go for bioinformatics. The primary reason is
historical — Languages like Python and R have historically been popular in the bioinformatics community due to their
ease of use, extensive libraries, and strong community support. Many existing bioinformatics tools and workflows are
already written in these languages, making it easier for new projects to build on top of existing solutions.

However, Go's simplicity, performance, and concurrency make it a strong fit for compute-heavy pipelines and portable command-
line tools. This list curates Go-based bioinformatics software that is maintained or still in use.

See [CONTRIBUTING.md](CONTRIBUTING.md) for curation and audit policy, and [ARCHIVED.md](ARCHIVED.md) for inactive
projects. Contributions are welcome via pull requests or issues.

See also [awesome-biology](https://github.com/raivivek/awesome-biology) and
[Awesome-Bioinformatics](https://github.com/danielecook/Awesome-Bioinformatics).

![Number of tools in the list over time](https://dissipative.github.io/awesome-bio-go/tools-over-time.svg)

## Table of Contents

- [Awesome Bioinformatics Software in Go](#awesome-bioinformatics-software-in-go)
  - [Table of Contents](#table-of-contents)
  - [Workflow and Pipeline Management](#workflow-and-pipeline-management)
  - [General Bioinformatics Libraries](#general-bioinformatics-libraries)
  - [Proteomics and Genomics Analysis](#proteomics-and-genomics-analysis)
  - [Sequence Analysis and Manipulation](#sequence-analysis-and-manipulation)
  - [Phylogenetics and Alignments](#phylogenetics-and-alignments)
  - [Variant Analysis and Manipulation](#variant-analysis-and-manipulation)
  - [Data Manipulation and Querying](#data-manipulation-and-querying)
  - [DICOM Parsing](#dicom-parsing)
  - [Name and Taxonomy Analysis](#name-and-taxonomy-analysis)
  - [Biochemistry](#biochemistry)
  - [Archived Projects](#archived-projects)
  - [License](#license)

## Workflow and Pipeline Management

- [SciPipe](https://github.com/scipipe/scipipe) — Workflow library embedded in the Go programming language,
focusing on complex workflow constructs, compiling to a single binary, and providing powerful file naming and
comprehensive audit reports for every output.
[ [Lampa et al., 2019](https://doi.org/10.1093/gigascience/giz044) | [web](https://scipipe.org/) ]
- [Funnel](https://github.com/calypr/funnel) — Toolkit for distributed task execution that implements the GA4GH Task
Execution Schemas API.

## General Bioinformatics Libraries

- [bíogo](https://github.com/biogo/biogo) — Bioinformatics library for Go.
[ [Kortschak et al., 2017](https://doi.org/10.21105/joss.00167) ]
- [bíogo/hts](https://github.com/biogo/hts) — Library to read and write SAM and BAM files, with BAI, CSI, and tabix
indexes and BGZF compression.
[ [Kortschak et al., 2017](https://doi.org/10.21105/joss.00168) ]
- [bix](https://github.com/brentp/bix) — Library to query tabix-indexed files, with a cache for repeated queries.
- [bgzip](https://github.com/shenwei356/bgzip) — Library and command-line tool to read and write blocked gzip (BGZF) files
in parallel, with random access (early).
- [Gonetics](https://github.com/pbenner/gonetics) — Go bioinformatics library.
- [Gonomics](https://github.com/vertgenlab/gonomics) — Toolkit and Go library for genomics and population genetics.
[ [Au et al., 2023](https://doi.org/10.1093/bioinformatics/btad516) ]
- [Poly](https://github.com/bebop/poly) — Library for synthetic biology and genetic engineering of organisms.
- [DnaDesign](https://github.com/Koeng101/dnadesign) — Library for automated genetic design: DNA sequence parsers, primers,
cloning simulation, and codon optimization. Started as a fork of Poly.
- [biostuff](https://github.com/fluhus/biostuff) — Minimalist computational biology packages: parsers for common file
formats, sequence alignment, Mash distance, and interval lookup.

## Proteomics and Genomics Analysis

- [Philosopher](https://github.com/Nesvilab/philosopher) — PeptideProphet, PTMProphet, ProteinProphet, iProphet, Abacus,
and FDR filtering.
[ [da Veiga Leprevost et al., 2020](https://doi.org/10.1038/s41592-020-0912-y) ]
- [GROOT](https://github.com/will-rowe/groot) — Resistome profiler that types antibiotic resistance genes in metagenomic
samples with variation graphs.
[ [Rowe and Winn, 2018](https://doi.org/10.1093/bioinformatics/bty387) ]
- [samql](https://github.com/maragkakislab/samql) — SQL-like query language for the SAM/BAM file format.
Stable; last commit on 2023-09-20.
[ [Lee and Maragkakis, 2021](https://doi.org/10.1186/s12859-021-04390-3) ]
- [Enhlink](https://gitlab.com/Grouumf/enhlinktools) — Infers enhancer-promoter linkages from single-cell ATAC-seq and
multiome data.
[ [Poirion et al., 2024](https://doi.org/10.1186/s13059-024-03374-9) ]

## Sequence Analysis and Manipulation

- [SeqKit](https://github.com/shenwei356/seqkit) — Cross-platform and ultrafast toolkit for FASTA/Q file manipulation.
[ [Shen et al., 2016](https://doi.org/10.1371/journal.pone.0163962) |
[Shen et al., 2024](https://doi.org/10.1002/imt2.191) ]
- [KMCP](https://github.com/shenwei356/kmcp) — Accurate metagenomic profiling and fast large-scale sequence/genome
searching.
[ [Shen et al., 2022](https://doi.org/10.1093/bioinformatics/btac845) ]
- [LexicMap](https://github.com/shenwei356/LexicMap) — Efficient nucleotide sequence alignment against millions of
prokaryotic genomes.
[ [Shen et al., 2025](https://doi.org/10.1038/s41587-025-02812-8) ]
- [bio](https://github.com/shenwei356/bio) — Lightweight and high-performance bioinformatics package in Golang.
- [unikmer](https://github.com/shenwei356/unikmer) — A versatile toolkit for k-mers with taxonomic information.
- [bwt](https://github.com/shenwei356/bwt) — Burrows-Wheeler Transform and FM-index in Golang.
Stable; last commit on 2023-04-07.
- [lexichash](https://github.com/shenwei356/lexichash) — Library that implements the LexicHash method to sketch and compare
sequences.
- [gofasta](https://github.com/benjamincjackson/gofasta) — Command-line utilities for genomic epidemiology.
[ [Jackson, 2022](https://doi.org/10.1093/bioinformatics/btac424) ]
- [spexs2](https://github.com/egonelbre/spexs2) — An exhaustive sequence pattern search tool.
[ [Rähni et al., 2022](https://doi.org/10.1038/s43856-022-00114-7) ]
- [Fur](https://github.com/EvolBioInf/fur) — Finds genomic regions that are unique to target genomes, as candidate
genetic markers.
[ [Haubold et al., 2021](https://doi.org/10.1093/bioinformatics/btab059) |
[Vieira Mourato et al., 2024](https://doi.org/10.1093/bioadv/vbae113) ]
- [Neighbors](https://github.com/EvolBioInf/neighbors) — Finds the genomes of a target organism and of its closest
relatives in GenBank and RefSeq, as input for marker discovery.
[ [Vieira Mourato et al., 2024](https://doi.org/10.1093/bioadv/vbae113) ]
- [Prim](https://github.com/EvolBioInf/prim) — Designs PCR primers and tests them with in silico PCR.
[ [Vieira Mourato et al., 2024](https://doi.org/10.1093/bioadv/vbae113) ]
- [Blini](https://github.com/fluhus/blini) — Lightweight nucleotide sequence search and dereplication (early).
[ [Lavon, 2026](https://doi.org/10.21105/joss.09494) ]
- [dsRNAmax](https://github.com/sfletc/dsRNAmax) — Designs double-stranded RNA for multiple target sequences and avoids
off-target matches. [ [Fletcher et al., 2025](https://doi.org/10.1093/nargab/lqaf064) ]

## Phylogenetics and Alignments

- [gotree](https://github.com/evolbioinfo/gotree) — Command-line tools and API to manipulate phylogenetic trees.
[ [Lemoine and Gascuel, 2021](https://doi.org/10.1093/nargab/lqab075) ]
- [goalign](https://github.com/evolbioinfo/goalign) — Command-line tools and API to manipulate multiple sequence
alignments. [ [Lemoine and Gascuel, 2021](https://doi.org/10.1093/nargab/lqab075) ]
- [CAMUS](https://github.com/jsdoublel/camus) — Infers level-1 phylogenetic networks from quartets and a constraint tree
(early).
[ [Willson and Warnow, 2026](https://doi.org/10.1093/bioinformatics/btag245) ]
- [PhyGeo](https://github.com/js-arias/phygeo) — Phylogenetic biogeography analysis with explicit geographic ranges and
dynamic paleogeography. [ [Arias, 2024](https://doi.org/10.1093/sysbio/syae051) ]
- [timetree](https://github.com/js-arias/timetree) — Library and command-line tool for time-calibrated phylogenetic trees.
- [ranges](https://github.com/js-arias/ranges) — Library and command-line tool for the geographic distribution ranges of
species, as points or probability densities on a pixelated globe.
- [wfa](https://github.com/shenwei356/wfa) — Library and command-line tool for the wavefront alignment algorithm (early).

## Variant Analysis and Manipulation

- [smoove](https://github.com/brentp/smoove) — Structural variant calling and genotyping with existing tools,
but smoothly.
- [vcfanno](https://github.com/brentp/vcfanno) — Annotate a VCF with other VCFs/BEDs/tabixed files.
[ [Pedersen et al., 2016](https://doi.org/10.1186/s13059-016-0973-5) ]
- [vcfgo](https://github.com/brentp/vcfgo) — Golang library to read, write, and manipulate files in the variant
call format.
- [goleft](https://github.com/brentp/goleft) — Collection of bioinformatics tools distributed under the MIT license
in a single static binary.
- [irelate](https://github.com/brentp/irelate) — Library for streaming overlap, distance, and nearest-neighbor queries on
sorted genomic intervals (BED, BAM, GFF, VCF).
- [excord](https://github.com/brentp/excord) — Extract SV signal from a BAM. Stable; last commit on 2018-07-26.

## Data Manipulation and Querying

- [taxonkit](https://github.com/shenwei356/taxonkit) — Practical and efficient NCBI Taxonomy Toolkit, supports creating
NCBI-style taxdump files for custom taxonomies like GTDB/ICTV.
[ [Shen and Ren, 2021](https://doi.org/10.1016/j.jgg.2021.03.006) ]
- [countminsketch](https://github.com/shenwei356/countminsketch) — Implementation of Count-Min Sketch in Golang.
- [csvtk](https://github.com/shenwei356/csvtk) — Cross-platform, efficient, and practical CSV/TSV toolkit in Golang.
[ [Shen et al., 2023](https://doi.org/10.5281/zenodo.8096728) ]
- [DVID](https://github.com/janelia-flyem/dvid) — Distributed, versioned data service for large image volumes and
segmentations in connectomics.
[ [Katz and Plaza, 2019](https://doi.org/10.3389/fncir.2019.00005) ]
- [atb-cli](https://github.com/AllTheBacteria/atb-cli) — Command-line tool to query the AllTheBacteria genomics database
and download genome assemblies (early).

## DICOM Parsing

- [dicom](https://github.com/suyashkumar/dicom) — High-performance DICOM medical image parser with library and CLI.

## Name and Taxonomy Analysis

- [GNfinder](https://github.com/gnames/gnfinder) — Finds scientific names in UTF8 texts, PDF files,
MS Word/Excel documents, URLs, etc.
[ [Mozzherin et al., 2024](https://doi.org/10.5281/zenodo.11584025) ]
- [GNparser](https://github.com/gnames/gnparser) — Splits scientific names into their semantic elements and normalizes
them.
[ [Mozzherin et al., 2017](https://doi.org/10.1186/s12859-017-1663-3) ]
- [GNverifier](https://github.com/gnames/gnverifier) — Verifies scientific names against more than 100 biodiversity
databases.

## Biochemistry

- [goChem](https://github.com/rmera/gochem) — A library for Computational Chemistry in the Go programming language.
[ [Domínguez et al., 2025](https://doi.org/10.1002/jcc.70004) ]

## Archived Projects

See [ARCHIVED.md](ARCHIVED.md) for projects that are archived, unmaintained, or removed.

## License

[![CC0](https://mirrors.creativecommons.org/presskit/buttons/88x31/svg/cc-zero.svg)](https://creativecommons.org/publicdomain/zero/1.0)
