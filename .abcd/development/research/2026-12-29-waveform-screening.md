# Visual checks for the Testimony mark, 29 December 2026

## Result

The [open question](../../work/issues/wontfix/iss-2612291534481051-the-five-bar-audio-mark-has-close-visual.md) concerns the five-bar icon. The comparison identifies close visual matches in speech software. No identical design appears in the material inspected. There is no clearance finding.

## Comparison

The comparison covers the plain five-bar waveform on a cyan, blue, and violet tile. Its middle bar is tallest, the second is taller than the fourth, and the outside bars are equal. The plain waveform appears on speech controls.

The [selected F06 design](../../work/decisions/dcn-2612291743181422-use-the-selected-f06-notch-mark-for.md) uses [three red sliders](../../../.github/assets/testimony.png) on the inner tracks. The [browser mark](../../../internal/webui/assets/ui.js) and [terminal version](../../../internal/cli/terminal.go) carry the same low, high, and middle settings. The comparison below covers the plain waveform only.

| Public example | Similarities and differences |
| --- | --- |
| [ParlaParla](https://parlaparla.io/) and its [published icon](https://parlaparla.io/favicon.svg) | The closest example is a dictation product. Five rounded light bars have the same middle peak and inner asymmetry on a blue and violet tile. The outside bars differ in height and the upper left is darker. |
| [Cue](https://apps.apple.com/us/app/cue-ai-note-taker-recorder/id6741517781) and [Transcribe Video to Text](https://apps.apple.com/gb/app/transcribe-video-to-text/id6450869485) | Each combines five light bars with a coloured background. Both have a symmetrical inner pair. |
| [US application 99517025](https://trademarks.justia.com/995/17/n-99517025.html) | The published description for audio software specifies a rounded square and five vertical bars with a central peak. A ring encloses the bars and the two sides mirror each other. This is a comparison with the filing description. |
| [Voices AI drawing](https://ttabvue.uspto.gov/ttabvue/ttabvue-92090527-CAN-4.pdf#page=5) | The design pairs five black bars with a name. The right inner bar is taller. The [application](https://ttabvue.uspto.gov/ttabvue/ttabvue-92090527-CAN-4.pdf#page=11) identifies US serial 99584338 for voice generation software. The [USPTO docket](https://ttabvue.uspto.gov/ttabvue/v?pno=91310946&pty=OPP) lists opposition pending. This record establishes a filing only. |

## Icon geometry

A separate comparison isolates the white bars from the tile. A local text check finds no literal match for the path commands among 107,291 entries in 21 public [icon sets](https://github.com/iconify/icon-sets). The same geometry can have different path commands, so this check alone cannot detect identical drawings.

A filter on names and drawing primitives selects 3,200 candidates. The local renderer handles 3,196. Four use masks, clipping or transforms outside this check. For each supported candidate, the comparison scales the visible bounds to a 144 × 144 grid and compares opaque pixels with the bars from the running interface. The check ignores the tile, colour and original proportions of the bounding box. A separate construction of the Testimony bars gives zero different pixels.

No candidate gives a pixel match. The closest in this subset is [MingCute Voice Fill](https://github.com/iconify/icon-sets/blob/f4daa15c8fffaa9c62afa209aa20f554b6019146/json/mingcute.json#L13273-L13275) with 1,836 different pixels. Its two inner bars are equal in height. [Tabler Waveform](https://tabler.io/icons/icon/waveform) has its highest bar to the right of centre, and [Lucide Audio Lines](https://lucide.dev/icons/audio-lines) uses six lines. These measurements describe the particular renderings and have no legal similarity threshold.

The collection identifiers for this check are `feather`, `tabler`, `heroicons`, `lucide`, `ph`, `material-symbols`, `mdi`, `carbon`, `ion`, `solar`, `hugeicons`, `ri`, `mingcute`, `bi`, `iconoir`, `fluent`, `icon-park-outline`, `octicon`, `akar-icons`, `teenyicons`, `simple-icons`.

## Limits

The visual comparison covers 382 Apple and 72 Google Play listings including incidental search results. It also uses public publisher artwork and text searches for related filings. No private artwork goes to an external service. General image search returns a rate limit. The sample cannot establish first use, worldwide availability, ownership or independent rights in the name.

The [UK Intellectual Property Office search guide](https://www.ipo.gov.uk/t-find-text-imagehelp.htm) identifies geometric shapes as a limitation of its online image search. The [WIPO Vienna Classification](https://nivilo.wipo.int/pdf/eng/vienna/vie10eng.pdf#page=122) groups multiple lines under 26.11.3, vertical lines under 26.11.7 and arrangements suggesting sound under 26.11.22. These are search leads, with no claim about how an examiner classifies this design.

[UK copyright guidance](https://www.gov.uk/copyright) explains automatic protection and the absence of a copyright register. [US copyright guidance](https://www.copyright.gov/help/faq/faq-protect.html) distinguishes qualifying logo artwork from the name itself. The [US Copyright Office manual, section 906.1](https://www.copyright.gov/comp3/chap900/ch900-visual-art.pdf#page=10) treats ordinary geometric shapes differently from a sufficiently creative arrangement of them. The [USPTO](https://www.uspto.gov/trademarks/search/likelihood-confusion) explains why similar marks for related goods can matter. These observations support professional review of the intended markets before public use. A full [UK search](https://www.gov.uk/search-for-trademark), international register review and rights assessment remain outside this review.
