// Pandoc Typst template for the Dytallix whitepapers.
// Used by build-pdfs.sh; pandoc fills the dollar-delimited placeholders.

#let accent = rgb("#0f8f7a")
#let rule-color = rgb("#c9d1cf")
// Section breaks: headings already carry a rule, so a Markdown "---" is only spacing.
#let divider() = v(0.4em)
#let horizontalrule = v(0.4em)

#set document(title: "$title$", author: "Dytallix")
#set page(
  paper: "us-letter",
  margin: (x: 24mm, top: 24mm, bottom: 26mm),
  footer: context {
    if counter(page).get().first() > 1 {
      set text(size: 8.5pt, fill: luma(110))
      grid(
        columns: (1fr, auto),
        [$title$ · $version$],
        counter(page).display("1"),
      )
    }
  },
)
#set text(font: "Libertinus Serif", size: 10.5pt, lang: "en")
#set par(justify: true, leading: 0.62em, spacing: 0.95em)
#set list(indent: 0.6em, spacing: 0.6em)
#set enum(indent: 0.6em, spacing: 0.6em)

// Pagination: a paragraph, a list or a table never splits across a page
// break. If one does not fit in the space left, it moves to the next page.
#set block(spacing: 0.95em)
#show par: it => block(breakable: false, it)
#show list: it => block(breakable: false, it)
#show enum: it => block(breakable: false, it)

#show heading: set text(font: "Libertinus Sans", weight: "semibold")
#show heading: set block(sticky: true)
#show heading.where(level: 1): it => block(above: 2em, below: 1em)[
  #set text(size: 15pt)
  #it.body
  #v(-0.45em)
  #line(length: 100%, stroke: 0.6pt + rule-color)
]
#show heading.where(level: 2): set text(size: 11.5pt)
#show heading.where(level: 2): set block(above: 1.5em, below: 0.8em)

#show link: set text(fill: accent)
#show raw: set text(font: "DejaVu Sans Mono", size: 8.2pt)
#show raw.where(block: true): it => block(
  width: 100%, fill: luma(246), stroke: 0.5pt + rule-color,
  radius: 2pt, inset: 8pt, breakable: false, it,
)
#show raw.where(block: false): box.with(
  fill: luma(243), inset: (x: 2pt), outset: (y: 2.5pt), radius: 1.5pt,
)

// Tables: left-aligned, light rules, shaded header, smaller type.
#show figure.where(kind: table): set block(breakable: false)
#show figure.where(kind: table): set align(left)
#show table: set text(size: 8.8pt)
#show table: set par(justify: false, leading: 0.5em)
#set table(
  stroke: 0.5pt + rule-color,
  inset: (x: 5pt, y: 4.5pt),
  fill: (_, y) => if y == 0 { rgb("#eef6f4") },
)
#show table.cell.where(y: 0): set text(weight: "semibold")
// Keep a row on one page instead of splitting a cell across a page break.
#set table.cell(breakable: false)

// Title page
#page(margin: (x: 24mm, y: 24mm), footer: none)[
  #set par(justify: false)
  #set align(center)
  #v(1fr)
  #image("$logo$", width: 58mm)
  #v(12mm)
  #text(font: "Libertinus Sans", size: 28pt, weight: "semibold")[Dytallix \ $short-title$]
  #v(8mm)
  #text(size: 12pt, fill: luma(60))[
    $version$ \
    $date$ \
    Network: #raw("$network$")
  ]
  #v(12mm)
  #block(width: 115mm)[
    #text(size: 9.5pt, fill: luma(110))[
      Draft for review. Mainnet has not launched and the code has not been independently audited.
    ]
  ]
  #v(1.4fr)
]

$body$
