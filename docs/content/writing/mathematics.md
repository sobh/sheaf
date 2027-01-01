---
order: 6
tags: [mathematics, equations, latex, formulas, mathml, pandoc, fonts]
---

# 🧮 Mathematics

Write an equation in TeX, between dollars. In a sentence, `$e^{i\pi} + 1 = 0$`
becomes $e^{i\pi} + 1 = 0$. Two dollars put it on a line of its own:

```latex
$$
\int_{-\infty}^{\infty} e^{-x^2}\,dx = \sqrt{\pi}
$$
```

$$
\int_{-\infty}^{\infty} e^{-x^2}\,dx = \sqrt{\pi}
$$

This needs [`pandoc`](https://pandoc.org). sheaf gives it all equations when it
builds, and keeps the results in `.sheaf/cache/`. The page has them as MathML,
which browsers show by themselves, without JavaScript. Without `pandoc`, or when
an equation has a mistake, it stays as code and sheaf warns. The build does not
fail, and `sheaf check` does not find such mistakes.

## ✍️ Ways to write it

| Write                       | For                                                 |
| --------------------------- | --------------------------------------------------- |
| `$x$`                       | An equation in a sentence                           |
| `` $`x`$ ``                 | The same, as GitHub also has it                     |
| `$$` on lines before and after | One on its own line, or over several lines       |
| `$$x$$` alone on a line     | The same, in short                                  |
| A code block named `math`   | The same, as GitHub also has it                     |

> [!TIP]
> In a table, write `\vert` for a vertical line: `|` ends the cell.

## 🔢 Numbers

`\tag` puts a number, or another mark, at the right:

```latex
$$
x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a} \tag{1}
$$
```

$$
x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a} \tag{1}
$$

An equation can have one. sheaf does not count them, and cannot link to them.

## 📋 Copying

Readers can copy an equation on its own line with the button beside it. It gives
the TeX as you wrote it, with `\tag` but without the dollars, and a new line
after it. It shows when they point at the equation, and always on a phone.
Equations in a sentence have none.

> [!NOTE]
> As for [code](markdown.md), the button needs JavaScript, and a site on `https`
> or `localhost`.

## 📐 Several lines

`aligned` lines them up at each `&`, and `\\` ends a line:

```latex
$$
\begin{aligned}
(a + b)^2 &= (a + b)(a + b) \\
          &= a^2 + 2ab + b^2
\end{aligned}
$$
```

$$
\begin{aligned}
(a + b)^2 &= (a + b)(a + b) \\
          &= a^2 + 2ab + b^2
\end{aligned}
$$

`cases`, `pmatrix`, `bmatrix`, and `array` work too:

$$
|x| = \begin{cases}
x  & \text{if } x \ge 0 \\
-x & \text{otherwise}
\end{cases}
\qquad
\begin{pmatrix} a & b \\ c & d \end{pmatrix}
$$

> [!NOTE]
> The lines inside an `array`, from `c|c` and `\hline`, are not shown: pandoc
> leaves them out. It also does not know your own commands from `\newcommand`.

## 💵 Dollars that are not mathematics

You rarely need to escape a dollar. An equation in a sentence has no space just
inside its dollars, and no letter or digit just outside them, so prices and
variables stay as they are:

| You write             | It is                                                |
| --------------------- | ---------------------------------------------------- |
| `$5 and $10`          | Text                                                 |
| `$5-$10`, `$5/$10`    | Text                                                 |
| `US$20`               | Text                                                 |
| `$HOME and $PATH`     | Text                                                 |
| `` `$x$` ``, as code  | Text                                                 |
| `from $5 to 10$`      | **An equation:** the second dollar is after the number |
| `from \$5 to 10\$`    | Text                                                 |

So write `\$` when one dollar is before a number and the next is after one, or
when you want to be sure.

## 🔧 Another program, or none

```toml
[math]
command = "/opt/pandoc/bin/pandoc"    # or "" to leave the dollars as text
```

> [!WARNING]
> sheaf runs this command when it builds. Build only sites that you trust.

## 🔤 The font

Three fonts for mathematics come with sheaf. Choose one in
[`theme/custom.css`](../look/custom-css.md):

```css
:root {
	--font-math: "STIX Two Math", math;
}
```

| Font                  | Looks                                                 |
| --------------------- | ----------------------------------------------------- |
| `"Latin Modern Math"` | As in LaTeX, and thin. This is the one at first       |
| `"STIX Two Math"`     | Like Times, and heavier, so clearer on a screen       |
| `"Libertinus Math"`   | Like the letters of a book                            |

> [!NOTE]
> Chrome draws the line of a root a little too high, so there is a small step
> where it meets the sign. The thicker the font, the more it shows: most in STIX
> Two Math.

A site gets them, in `fonts/`, only when it has equations. A browser fetches just
the one that you choose, once, for the first page with an equation: 380 to
550 kB. For a font of your own, see the [examples](../look/examples.md#-mathematics).
