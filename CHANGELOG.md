# 📜 Changelog

## 0.1.0 (2027-01-02)

### ✨ Features

* menus of links, links in a new tab, and the order of the icons ([7e4e1fa](https://github.com/sobh/sheaf/commit/7e4e1fa45785461511106986b4eaf5b79f20a6f3))
* add styles, search, translations, mathematics, exports and more ([e0b1e3c](https://github.com/sobh/sheaf/commit/e0b1e3ce34cc5016faa8953e7d058f98d8ae8297))
* **action:** build a site for GitHub Pages in one step ([9d095e4](https://github.com/sobh/sheaf/commit/9d095e4c321a7a9241bdd8b2f79ca27b0c971007))
* **build:**
  * write tag pages, the A–Z page and the sitemap ([edd9d2a](https://github.com/sobh/sheaf/commit/edd9d2aef41eef62993d5d49a6ff8ee7cc4bac0f))
  * run the pipeline with golden tests ([4cd49ef](https://github.com/sobh/sheaf/commit/4cd49ef9e7b9caa10e7a848751b11f18151f3210))
* **cli:**
  * add sheaf serve ([8b3e5f3](https://github.com/sobh/sheaf/commit/8b3e5f332f15d0a5c225883db90e4344f0184698))
  * add sheaf theme ([e5b1ec9](https://github.com/sobh/sheaf/commit/e5b1ec9b95f357b4d01fa2ddfa268015d919c133))
  * add build, check and help commands ([8936ea8](https://github.com/sobh/sheaf/commit/8936ea8ccc335ee18ef278b11c199a7142e17ba9))
* **config:** read optional sheaf.toml ([57faa08](https://github.com/sobh/sheaf/commit/57faa087a9b5e427876347d9112d88c79a35e6c4))
* **epub:** write a site as an EPUB 3 book ([d3df1b2](https://github.com/sobh/sheaf/commit/d3df1b2ca479145edbc7d3a0449945b7251df03d))
* **generate:** add the A–Z page and tag pages ([c5f37f5](https://github.com/sobh/sheaf/commit/c5f37f58b6706c506b02da52e7b3d797f81a466a))
* **links:** resolve, rewrite and check links ([d4c41eb](https://github.com/sobh/sheaf/commit/d4c41eb3d5e6bb5c7f32ea41e3e6e2ad4be1da6c))
* **load:** walk the root and read front matter ([e3c5b75](https://github.com/sobh/sheaf/commit/e3c5b75d342250335d35b80def5d30f18a37fbfa))
* **man:** add the manual pages sheaf(1) and sheaf.toml(5) ([82b916d](https://github.com/sobh/sheaf/commit/82b916d653a7aea9b807cb591675a928f14a608d))
* **markdown:**
  * pass raw HTML through ([f190e9e](https://github.com/sobh/sheaf/commit/f190e9e6c4bdd8efe6f7c337d570f9625dbead33))
  * render GFM callouts as asides ([5d07955](https://github.com/sobh/sheaf/commit/5d07955b2cf733125fa9709f465502fb1f5d97da))
  * parse pages with GitHub heading IDs ([06a6254](https://github.com/sobh/sheaf/commit/06a6254b09489fe9e0cdc5d99260a2ba420eb340))
* **mermaid:** render diagrams to SVG at build time ([113d2e0](https://github.com/sobh/sheaf/commit/113d2e0a76ae777a7ac0b0b59fa1a2ba20f35570))
* **nav:** build the folder tree and sections ([2a78b36](https://github.com/sobh/sheaf/commit/2a78b360191603624d5a32c6034196a21279dacd))
* **output:** write builds safely through a temp folder ([ff38209](https://github.com/sobh/sheaf/commit/ff38209a4cf679653ce62beed47cdca029509487))
* **render:** render pages with the theme template ([d387a5d](https://github.com/sobh/sheaf/commit/d387a5d8203b449456249d662a7889d2dcf3ea46))
* **serve:** warn when serving on a non-loopback address ([f82c8ae](https://github.com/sobh/sheaf/commit/f82c8ae38aaf89fc8f3eb846de213e9faf4bcdcd))
* **single:** join a built site into one HTML file ([90eb797](https://github.com/sobh/sheaf/commit/90eb797c1c972f8029d454f3609db8a14814b5ba))
* **site:**
  * add languages, landing pages and buttons to the page model ([916aed2](https://github.com/sobh/sheaf/commit/916aed248da34be5540b476e5a62c6b3fd94312a))
  * add page, metadata and problem types ([6fba10a](https://github.com/sobh/sheaf/commit/6fba10a6e80919ce2dc6f41509ad687fb204416b))
* **sitemap:** write sitemap.xml and robots.txt ([e2c48ea](https://github.com/sobh/sheaf/commit/e2c48ead017c1d29754716761ee46f32588b0371))
* **tags:** normalise, inherit and index tags ([5e5d8fc](https://github.com/sobh/sheaf/commit/5e5d8fc1790918993bd13dbcd1228464571306ca))
* **theme:**
  * optional sheaf.js for sidebar width and search ([6044439](https://github.com/sobh/sheaf/commit/60444397d116b53e5c820f5e173aa26e492150b5))
  * highlight code from tokens, Open Graph, site links ([056ec02](https://github.com/sobh/sheaf/commit/056ec02e5353836bb4e951c6c111a73efbb0a472))
  * add the built-in theme and overrides ([8cfeb7c](https://github.com/sobh/sheaf/commit/8cfeb7c0972f437912d5aa946e97aafceb9ecbab))

### 🐞 Bug Fixes

* never treat a folder holding the output marker as source ([cd97824](https://github.com/sobh/sheaf/commit/cd9782482d3903a4a86d1365e292d710e4ddf612))
* safe tag names, tag index at tags.html, sitemap checks ([e2a1fb5](https://github.com/sobh/sheaf/commit/e2a1fb5f34956c762ef6a8267065442999a80520))
* section IDs, no such file, one title rule ([5300ece](https://github.com/sobh/sheaf/commit/5300ece434eef50a1b02c4ac6db999346de97a6e))
* site title and brand without a home page ([ffee0e1](https://github.com/sobh/sheaf/commit/ffee0e1874bfc09eeb6ec79411af976b6b7b84d4))
* **build:**
  * static replaces sitemap and robots, escape url, reject userinfo ([b81f7c2](https://github.com/sobh/sheaf/commit/b81f7c251856c587e141b1c3a960c66b23d3aff1))
  * check reports what build refuses, honest counts ([72f0b0a](https://github.com/sobh/sheaf/commit/72f0b0a90577d148b6006d0a424fd369cd9df98e))
* **cli:** flags after ROOT, --output, paths editors can open ([14f0c02](https://github.com/sobh/sheaf/commit/14f0c02bfca8eab027e7bc4966ffab1b7db2e9c8))
* **config:** reject unknown keys in sheaf.toml ([4ef8eeb](https://github.com/sobh/sheaf/commit/4ef8eeb8ad465cf64964d8df0669fd60c6193997))
* **links:**
  * escape page links like the nav does ([9f3f8f2](https://github.com/sobh/sheaf/commit/9f3f8f2eebf1ee970c1907f11a36872f5db4b780))
  * keep queries, refuse hidden or outside files ([558fe56](https://github.com/sobh/sheaf/commit/558fe562e5bbb1873f47b45cad62264bcd0931dc))
* **load:** handle empty and spaced fences, BOM, unreadable files ([f253fd7](https://github.com/sobh/sheaf/commit/f253fd78e2da919573798f35ee9e55c8fa68660b))
* **markdown:**
  * callouts only at top level, drop marker links ([c23bfb2](https://github.com/sobh/sheaf/commit/c23bfb249d579bcfed55666fa78f5e0d8a420dd4))
  * decode entities, keep autolinks, exact link lines ([d47ee78](https://github.com/sobh/sheaf/commit/d47ee787cef004ee6ae6c35131d69640c72e8e9b))
* **mermaid:**
  * write sheaf-mermaid.json atomically ([57d86bc](https://github.com/sobh/sheaf/commit/57d86bce2b7a605feebf352e223721dcb6ccc564))
  * unique temp files, timeouts, strict config, SVG check ([941d4e1](https://github.com/sobh/sheaf/commit/941d4e1164b74b786ec515e59011542e072b8781))
* **nav:** stable ties, no root crumb without index ([dccf286](https://github.com/sobh/sheaf/commit/dccf28659e62fda67ebbdea9baaac3897792564b))
* **render:** links for index-less sections, stable backlinks ([016bc75](https://github.com/sobh/sheaf/commit/016bc75a94347bfa9001d068e5585e378c447e9d))
* **serve:** no 404 during rebuilds, hide dotfiles and listings, watch first ([bd4c56c](https://github.com/sobh/sheaf/commit/bd4c56c1eeb1dc805202b2aa912cbd07254a5e0d))
* **theme:**
  * sheaf.js scoped and safe, atomic sheaf theme, diagram CSS ([74dcea6](https://github.com/sobh/sheaf/commit/74dcea6196d9acbd1ae86289cf2f7346de94f642))
  * no breakpoint gap, readable code colours ([60478f0](https://github.com/sobh/sheaf/commit/60478f005f267a661666c5a688af16644996146b))
  * follow symlinked theme files ([4a4ec17](https://github.com/sobh/sheaf/commit/4a4ec17c4b0aa2eb66ab6ecd1be43644b6d9a700))
  * fallback layout, tokens only, safer overrides ([9835f03](https://github.com/sobh/sheaf/commit/9835f037ef51789b2d2311e9b0e0144d5670d1f7))

### 📝 Documentation

* link to the new address of the project on GitLab ([5efdee3](https://github.com/sobh/sheaf/commit/5efdee3dc1767071ca5489c7e625f75e4a0e0215))
* show where the source is, and one button for the settings ([ec856cd](https://github.com/sobh/sheaf/commit/ec856cdf73d5ab4d6e9a981d82d11e5f663d6ee2))
* license sheaf under the GPL, version 3 or later ([9f5bed1](https://github.com/sobh/sheaf/commit/9f5bed154f7501d94765860e723b308e3fce3322))
* add the documentation in English and Arabic ([5f0db0e](https://github.com/sobh/sheaf/commit/5f0db0ec8a6b0cad880db96f16ada43086d83379))
* document serve, trust and CSP notes; ci: race, openbsd vet, concurrency ([08081f9](https://github.com/sobh/sheaf/commit/08081f9a83829ba4325031db7ecf0e142a8b46e3))
* add the README and CI ([3ab63b1](https://github.com/sobh/sheaf/commit/3ab63b1e4b88a4a4ff7b8413295a949602559d66))
* **release:** explain releases, the download, and the action ([585fc42](https://github.com/sobh/sheaf/commit/585fc42d9328189c17a1a816de39feaca3266f52))
* **spec:** bring the design and README in line with the code ([f0f1245](https://github.com/sobh/sheaf/commit/f0f124523c32e7d945469d5419723374a9c29f29))
