# CONTRIBUTING.md

Thank you for improving this list.

## Maintenance policy

This list is curated. The main list includes projects that are maintained or still in use and that we can recommend.
Other projects belong in [ARCHIVED.md](ARCHIVED.md).

Last full audit: 2027-01-02.

### Archive rule

A finished tool can stay useful without new commits. Age alone does not move an entry to
[ARCHIVED.md](ARCHIVED.md). The last activity is the later of the last commit on the default branch and the latest
release.

| Case                                                                  | Action                                  |
|-----------------------------------------------------------------------|-----------------------------------------|
| Repository archived or removed, or the author ended the support       | Move to ARCHIVED.md                     |
| Last activity less than 3 years ago                                   | Keep                                    |
| Last activity more than 3 years ago, with a sign of use               | Keep, add "Stable; last commit on DATE" |
| Last activity more than 3 years ago, with no sign of use              | Move to ARCHIVED.md                     |

One sign of use is enough:

- An active project depends on the tool, for example in its `go.mod`.
- A paper from the last 2 years uses or cites the tool.
- People, not bots, opened an issue or a pull request in the last 12 months.

## Audit checklist

- Confirm the repository is reachable and not removed.
- Check whether the repository is archived.
- Update the description to match the repository summary or README.
- Apply the [archive rule](#archive-rule). Give each moved entry a short status note.

## Discovery workflow (ad hoc)

Use these sources to find new Go bioinformatics tools, then record candidates in `AUDIT_LOG.md`.

### Primary sources

- GitHub search (language: Go + bio keywords).
- GitHub topics (bioinformatics, genomics, proteomics, metagenomics, sequencing).
- Related lists: Awesome Bioinformatics and Awesome Biology.

### Go ecosystem sources

- pkg.go.dev search for bioinformatics and genomics keywords.
- Go wiki package index (filter by bioinformatics terms).

### Publications and announcements

- Bioinformatics journals, preprints (arXiv), conference proceedings, and lab blog posts.

### Example GitHub queries

- `language:Go bioinformatics`
- `language:Go genomics OR metagenomics OR proteomics`
- `language:Go sequence analysis`
- `language:Go VCF OR BAM OR FASTA OR FASTQ`
- `topic:bioinformatics language:Go`

## Triage criteria

Add a candidate only if it meets all of these:

- Go is the main implementation language, and the bioinformatics domain fit is clear.
- The Go source code is public. Readers use this list to find libraries and code for their own development, so a
  repository that holds only binaries does not qualify.
- Not archived and not removed.
- Active: recent commit or release within the last 12 months. If a tool on this list depends directly on a library, the
  limit for that library is 3 years, as in the [archive rule](#archive-rule).
- At least one signal:
  - 20+ citations of a paper about the tool.
  - A peer-reviewed paper about the tool, with any number of citations.
  - 30+ stars on GitHub.
  - For a library: a tool on this list depends on it directly, for example in its `go.mod`.

A paper about a file format, a standard, or an earlier project is not a paper about the tool.

Decide "Add" or "Reject" for each candidate, and record the reason in `AUDIT_LOG.md`. Check a rejected candidate again
after 6 months, or earlier if its data changed clearly.

### Early note

If a new project qualifies but has fewer than 20 citations, add an "early" note to its entry.

## List placement conventions

- Keep the main list for tools that are maintained or still in use.
- Move other projects to [ARCHIVED.md](ARCHIVED.md) by the [archive rule](#archive-rule).
- Within sections, optionally group by CLI, library, or workflow if it improves clarity.

## Key tools audit

| Tool                                                   | Last checked | Notes                     |
|--------------------------------------------------------|--------------|---------------------------|
| [SciPipe](https://github.com/scipipe/scipipe)          | 2027-01-02   | Last commit on 2024-07-04 |
| [Philosopher](https://github.com/Nesvilab/philosopher) | 2027-01-02   | Active                    |
| [SeqKit](https://github.com/shenwei356/seqkit)         | 2027-01-02   | Active                    |
| [KMCP](https://github.com/shenwei356/kmcp)             | 2027-01-02   | Active                    |
| [smoove](https://github.com/brentp/smoove)             | 2027-01-02   | Last commit on 2024-06-17 |
| [taxonkit](https://github.com/shenwei356/taxonkit)     | 2027-01-02   | Active                    |
| [csvtk](https://github.com/shenwei356/csvtk)           | 2027-01-02   | Active                    |
| [dicom](https://github.com/suyashkumar/dicom)          | 2027-01-02   | Active                    |
