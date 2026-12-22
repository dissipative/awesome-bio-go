# Awesome Bioinformatics Software in Go

There are several reasons why there isn't as much software written in Go for bioinformatics. The primary reason is
historical — Languages like Python and R have historically been popular in the bioinformatics community due to their
ease of use, extensive libraries, and strong community support. Many existing bioinformatics tools and workflows are
already written in these languages, making it easier for new projects to build on top of existing solutions.

However, Go's simplicity, performance, and concurrency make it a strong fit for compute-heavy pipelines and portable command-
line tools. This list curates Go-based bioinformatics software that is actively maintained and useful in practice.

See [CONTRIBUTING.md](CONTRIBUTING.md) for curation and audit policy, and [ARCHIVED.md](ARCHIVED.md) for inactive
projects. Contributions are welcome via pull requests or issues.

See also [awesome-biology](https://github.com/raivivek/awesome-biology) and
[Awesome-Bioinformatics](https://github.com/danielecook/Awesome-Bioinformatics).

## Table of Contents

- [Awesome Bioinformatics Software in Go](#awesome-bioinformatics-software-in-go)
  - [Table of Contents](#table-of-contents)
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

## General Bioinformatics Libraries

- [Gonomics](https://github.com/vertgenlab/gonomics) — Toolkit and Go library for genomics and population genetics.
[ [Au et al., 2023](https://doi.org/10.1093/bioinformatics/btad516) ]

## Proteomics and Genomics Analysis

- [Philosopher](https://github.com/Nesvilab/philosopher) — PeptideProphet, PTMProphet, ProteinProphet, iProphet, Abacus,
and FDR filtering.
[ [da Veiga Leprevost et al., 2020](https://doi.org/10.1038/s41592-020-0912-y) ]
- [GROOT](https://github.com/will-rowe/groot) — Resistome profiler that types antibiotic resistance genes in metagenomic
samples with variation graphs.
[ [Rowe and Winn, 2018](https://doi.org/10.1093/bioinformatics/bty387) ]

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
- [gofasta](https://github.com/benjamincjackson/gofasta) — Command-line utilities for genomic epidemiology.
[ [Jackson, 2022](https://doi.org/10.1093/bioinformatics/btac424) ]
- [spexs2](https://github.com/egonelbre/spexs2) — An exhaustive sequence pattern search tool.
[ [Rahni et al., 2022](https://doi.org/10.1038/s43856-022-00114-7) ]

## Phylogenetics and Alignments

- [gotree](https://github.com/evolbioinfo/gotree) — Command-line tools and API to manipulate phylogenetic trees.
[ [Lemoine and Gascuel, 2021](https://doi.org/10.1093/nargab/lqab075) ]
- [goalign](https://github.com/evolbioinfo/goalign) — Command-line tools and API to manipulate multiple sequence
alignments. [ [Lemoine and Gascuel, 2021](https://doi.org/10.1093/nargab/lqab075) ]
- [CAMUS](https://github.com/jsdoublel/camus) — Infers level-1 phylogenetic networks from quartets and a constraint tree
(early).
[ [Willson and Warnow, 2026](https://doi.org/10.1093/bioinformatics/btag245) ]

## Variant Analysis and Manipulation

- [vcfanno](https://github.com/brentp/vcfanno) — Annotate a VCF with other VCFs/BEDs/tabixed files.
[ [Pedersen et al., 2016](https://doi.org/10.1186/s13059-016-0973-5) ]

## Data Manipulation and Querying

- [taxonkit](https://github.com/shenwei356/taxonkit) — Practical and efficient NCBI Taxonomy Toolkit, supports creating
NCBI-style taxdump files for custom taxonomies like GTDB/ICTV.
[ [Shen and Ren, 2021](https://doi.org/10.1016/j.jgg.2021.03.006) ]
- [csvtk](https://github.com/shenwei356/csvtk) — Cross-platform, efficient, and practical CSV/TSV toolkit in Golang.
[ [Shen et al., 2023](https://doi.org/10.5281/zenodo.8096728) ]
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

## Biochemistry

- [goChem](https://github.com/rmera/gochem) — A library for Computational Chemistry in the Go programming language.
[ [Dominguez et al., 2025](https://doi.org/10.1002/jcc.70004) ]

## Archived Projects

See [ARCHIVED.md](ARCHIVED.md) for projects that are archived, unmaintained, or removed.

## License

[![CC0](https://mirrors.creativecommons.org/presskit/buttons/88x31/svg/cc-zero.svg)](https://creativecommons.org/publicdomain/zero/1.0)
