package extkit

// scriptExts son extensiones de archivos que se ejecutan.
var scriptExts = set(".sh", ".bash", ".zsh", ".fish", ".ksh", ".csh", ".py", ".pyw", ".pyc", ".pyz", ".js", ".mjs", ".cjs", ".jsx",
	".ts", ".mts", ".cts", ".tsx", ".rb", ".pl", ".pm", ".php", ".lua", ".jar", ".class", ".ps1", ".psm1", ".bat", ".cmd", ".com",
	".exe", ".dll", ".so", ".dylib", ".node", ".wasm", ".vbs", ".wsf", ".hta", ".scpt", ".applescript", ".command", ".awk", ".tcl",
	".groovy", ".kts", ".r", ".jl", ".desktop", ".service", ".app", ".msi", ".deb", ".rpm", ".run")

// inertExts son documentos, datos y recursos que no se ejecutan.
var inertExts = set(".md", ".mdx", ".mdc", ".markdown", ".txt", ".rst", ".adoc", ".tex", ".bib", ".csv", ".tsv", ".json", ".jsonl",
	".yaml", ".yml", ".toml", ".xml", ".xsd", ".xsl", ".dtd", ".html", ".htm", ".css", ".svg", ".png", ".jpg", ".jpeg", ".gif",
	".webp", ".avif", ".ico", ".bmp", ".pdf", ".ttf", ".otf", ".woff", ".woff2", ".eot", ".docx", ".xlsx", ".pptx", ".dotx", ".potx",
	".odt", ".ods", ".odp", ".mp3", ".mp4", ".wav", ".ogg", ".webm", ".log", ".lock", ".license", ".sql", ".graphql", ".proto",
	".gitignore", ".gitattributes", ".editorconfig")

// inertNames son archivos conocidos sin extensión.
var inertNames = set("license", "licence", "notice", "readme", "changelog", "authors", "contributors", "copying", "version", "agents",
	"todo", "credits", ".gitkeep", ".keep", ".gitignore", ".gitattributes", ".editorconfig")

func set(ss ...string) map[string]bool {
	out := make(map[string]bool, len(ss))
	for _, s := range ss {
		out[s] = true
	}
	return out
}
