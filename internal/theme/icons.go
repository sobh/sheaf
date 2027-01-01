package theme

// BarIcons are the names of what is at the end of the top bar, in its usual order:
// each that of its key in sheaf.toml.
var BarIcons = []string{"search", "links", "pages-index", "tags", "translations", "switches"}

// LinkIcons are the icons that a link in sheaf.toml can ask for by name. Each is
// --icon-NAME in style.css. "git" is for any other place with code.
var LinkIcons = []string{"github", "gitlab", "codeberg", "forgejo", "sourcehut", "git", "blog"}
