<p align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=0:111827,100:0F766E&height=170&section=header&text=Go%20Template%20Escaping%20Lab&fontSize=34&fontColor=F8FAFC&animation=fadeIn" width="100%" alt="Animated project header">
</p>
<p align="center">
  <img src="https://readme-typing-svg.demolab.com?font=Fira+Code&size=21&duration=2600&pause=700&color=2DD4BF&center=true&vCenter=true&width=760&lines=See%20how%20html%2Ftemplate%20escapes%20untrusted%20values" alt="Animated project tagline">
</p>
<p align="center">
  <img src="https://img.shields.io/github/license/CyberLoop-dev/go-template-escaping-lab?style=for-the-badge" alt="MIT license">
  <img src="https://img.shields.io/github/languages/top/CyberLoop-dev/go-template-escaping-lab?style=for-the-badge" alt="Top language">
  <img src="https://img.shields.io/github/stars/CyberLoop-dev/go-template-escaping-lab?style=for-the-badge" alt="GitHub stars">
  <img src="https://img.shields.io/github/last-commit/CyberLoop-dev/go-template-escaping-lab?style=for-the-badge" alt="Last commit">
</p>
<p align="center"><img src="assets/mark.svg" width="190" alt="Go Template Escaping Lab project mark"></p>

## 🧭 Overview

A dependency-free Go CLI demonstrating context-aware output escaping with the standard library's `html/template`. It renders untrusted sample text into HTML text, attributes, and a link destination so the resulting output can be inspected safely as text.

## ✨ Features

- 🛡️ Show automatic escaping of HTML-looking text.
- 🔗 Demonstrate URL-context filtering for a non-HTTP scheme.
- 🧭 Compare the original input with the rendered HTML output.
- 📦 Use only Go's standard library; no server or external service is required.

## 🖥️ Demo

No hosted demo is published. Run the local examples with the commands below. Sample inputs are included in the repository.

## 🚀 Quick Start

```bash
go run .
```
Requires Go 1.21 or newer.

## 🧰 Tech Stack

- **Go 1.21+** — `html/template`, `bytes`, and the standard library
- **No external dependencies**

## 📁 Folder Structure

```text
go.mod
main.go
assets/mark.svg
README.md
LICENSE
.gitignore
```

## 🗺️ Roadmap

- 🧪 Add tests for HTML text, attributes, and URL contexts.
- 📚 Add a short explanation of context-sensitive escaping.
- 🔎 Add examples for template composition and named templates.

## 🤝 Contributing

- 🧩 Open an issue with a reproducible example or a focused improvement.
- 🔧 Keep pull requests small and document any output changes.
- 📝 Add sample data when introducing a new analysis mode.

## 📄 License

MIT License. See [LICENSE](LICENSE).

<p align="center"><img src="https://capsule-render.vercel.app/api?type=waving&color=0:0F766E,100:111827&height=100&section=footer&animation=fadeIn" width="100%" alt="Animated wave footer"></p>
