package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"text/template"
	"unicode"
)

func minifyCSS(in string) ([]byte, string) {
	cmd := exec.Command("sass", "--no-source-map", "--style=compressed", in)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			panic(fmt.Sprintf("sass failed on %s: %s", in, string(ee.Stderr)))
		}
		panic(err)
	}
	if len(out) == 0 {
		panic("sass produced empty output for " + in)
	}
	sum := sha256.Sum256(out)
	return out, hex.EncodeToString(sum[:8])
}

func compressBrotliDir(dir string) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		switch filepath.Ext(p) {
		case ".html", ".css", ".xml", ".txt":
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		panic(err)
	}

	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	for _, f := range files {
		wg.Add(1)
		sem <- struct{}{}
		go func(p string) {
			defer wg.Done()
			defer func() { <-sem }()
			if out, err := exec.Command("brotli", "-f", "-q", "11", p).CombinedOutput(); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("brotli failed on %s: %w: %s", p, err, string(out))
				}
				mu.Unlock()
			}
		}(f)
	}
	wg.Wait()
	if firstErr != nil {
		panic(firstErr)
	}
}

func hidesSubscribe(body string) bool {
	return (strings.Contains(body, "#subscribe {") && strings.Contains(body, "display: none")) ||
		strings.Contains(body, "footer {display: none;}")
}

var SECTIONS = []struct {
	name string
	ctx  map[string]any
}{
	{
		"notes",
		map[string]any{
			"Tag":     "Notes by a software developer",
			"Section": "Notes",
		},
	},
	{
		"letters",
		map[string]any{
			"Tag":     "Letters by a software developer",
			"Section": "Letters",
		},
	},
	{
		"lists",
		map[string]any{
			"Tag":     "Phil Eaton's Lists",
			"Section": "Lists",
		},
	},
	{
		"shouldiwriteablogpostaboutit",
		map[string]any{
			"Tag":     "Should I write a blog post about it? Yes.",
			"Section": "",
		},
	},
	{
		"home",
		map[string]any{
			"Tag":     "Phil Eaton",
			"Section": "",
		},
	},
}

type Doc struct {
	Title        string
	Date         string
	Tags         []string
	Body         string
	CanonicalURL string
}

func transform(body []rune) string {
	outWriter := &strings.Builder{}
	var prev rune
	var i int

outer:
	for i < len(body) {
		if i > 0 {
			prev = body[i-1]
		}

		c := body[i]
		// Support for headers
		if (i == 0 || prev == '\n') && c == '#' {
			var headerNumber = 0
			for c == '#' {
				i++
				headerNumber++
				c = body[i]
			}

			var header []rune
			for !(c == '\r' || c == '\n') {
				i++
				header = append(header, c)
				c = body[i]
			}

			transformed := strings.TrimSpace(transform(header))
			headerId := ""
			for _, c := range transformed {
				if unicode.IsLetter(c) || unicode.IsNumber(c) {
					headerId += string(c)
				}
			}

			fmt.Fprintf(outWriter, "<h%d id=\"%s\">%s</h%d>", headerNumber, headerId, transformed, headerNumber)
			continue
		}

		// Support for strikethough
		if (c == '~' && i < len(body)-4 && body[i+1] == '~') {
			i = i + 2
			start := i
			var prev rune = body[i]
			c = body[i+1]
			for i < len(body) {
				if prev == '~' && c == '~' {
					break
				}
				prev = c
				i++
				c = body[i] 
			}
			// Skip past final ~
			i++

			transformed := strings.TrimSpace(transform(body[start:i-2]))
			fmt.Fprintf(outWriter, "<s>%s</s>", transformed)
			continue
		}

		// Support for lists
		// if (c == '-') {
		// 	tmpI := i
		// 	tmpC := body[tmpI]
		// 	allSpaces := true
		// 	for tmpC != '\n' && tmpI >= 0 {
		// 		tmpI--
		// 		tmpC = body[tmpI]
		// 		if !unicode.IsSpace(tmpC) {
		// 			allSpaces = false
		// 			break
		// 		}
		// 	}

		// 	// In a list
		// 	if allSpaces {
		// 		inList = true
		// 	}
		// 	i++
		// 	c = body[i]
			
			
		// 	fmt.Fprintf(outWriter, "<ul>%s</ul>")
		// }


		// Support for inline code
		if (c == '`') {
			i++
			start := i
			c = body[i]
			for c != '`' {
				i++
				c = body[i]
			}
			i++

			fmt.Fprintf(outWriter, "<code>%s</code>", string(body[start:i-1]))
			continue
		}

		// Support for links
		if (c == '[') {
			tmpI := i
			tmpC := body[tmpI]

			oldI := tmpI
			for tmpC != ']' {
				tmpI++
				tmpC = body[tmpI]
			}
			linkText := body[oldI+1:tmpI]

			// Found ending ], now look for (
			tmpI++
			tmpC = body[tmpI]
			if tmpC == '(' {
				oldI = tmpI
				for tmpC != ')' {
					tmpI++
					tmpC = body[tmpI]
				}
				linkHref := body[oldI+1: tmpI]

				fmt.Fprintf(outWriter, `<a href="%s">%s</a>`, string(linkHref), transform(linkText))
				i = tmpI + 1
				continue outer
			}
		}

		outWriter.WriteRune(c)
		i++
	}

	return outWriter.String()
}

func assert[T comparable](a, b T) {
	if a != b {
		panic(fmt.Sprintf("Expected %v to equal %v", a, b))
	}
}

func test() {
	assert(transform([]rune(`
# Hey

[`+"`"+`hello`+"`"+`](google.com)`)), `
<h1 id="Hey">Hey</h1>

<a href="google.com"><code>hello</code></a>`)

	assert(transform([]rune(`
~~ a~~
`)), `
<s>a</s>
`)
}

// Returns the doc and the last modified time
func parseDoc(docPath string) (Doc, string) {
	file, err := os.Stat(docPath)
	if err != nil {
		panic(err)
	}
	lastModified := file.ModTime().Format("2006-01-02")

	contents, err := os.ReadFile(docPath)
	if err != nil {
		panic(err)
	}

	sections := strings.Split(string(contents), "---")
	header := sections[0]
	body := sections[1]

	var d Doc

	for _, line := range strings.Split(header, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, "=")
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		switch key {
		case "title":
			d.Title = value
		case "date":
			d.Date = value
		case "tags":
			d.Tags = strings.Split(value, ",")
		}
	}

	d.Body = transform([]rune(body))

	return d, lastModified
}

func buildSection(t *template.Template, section string, ctx map[string]any, mailHTML string) {
	files, err := os.ReadDir(path.Join(section, "posts"))
	if err != nil {
		panic(err)
	}

	sitemap := `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`

	for _, f := range files {
		inputPath := path.Join(section, "posts", f.Name())
		fmt.Println("Building", inputPath)
		doc, modified := parseDoc(inputPath)

		outputPath := path.Join(section, "build", f.Name())
		if strings.HasSuffix(f.Name(), ".md") {
			outputPath = outputPath[:len(outputPath)-4] + ".html"
		}

		o, err := os.Create(outputPath)
		if err != nil {
			panic(err)
		}

		canonicalEnd := "/"
		if f.Name() != "index.html" {
			canonicalEnd = "/" + f.Name()
		}
		doc.CanonicalURL = ctx["Domain"].(string) + canonicalEnd

		siteMapURL := doc.CanonicalURL
		if canonicalEnd == "/" {
			siteMapURL = ctx["Domain"].(string)
		}
		sitemap += fmt.Sprintf(`
  <url>
    <loc>https://%s</loc>
    <lastmod>%s</lastmod>
  </url>`, siteMapURL, modified)

		ctx["Page"] = doc
		if f.Name() == "index.html" || hidesSubscribe(doc.Body) {
			ctx["Mail"] = ""
		} else {
			ctx["Mail"] = mailHTML
		}
		err = t.Execute(o, ctx)
		if err != nil {
			panic(err)
		}

		err = o.Close()
		if err != nil {
			panic(err)
		}
	}

	sitemap += "\n</urlset>"
	err = os.WriteFile(path.Join(section, "build", "sitemap.xml"), []byte(sitemap), os.ModePerm)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(path.Join(section, "build", "robots.txt"), []byte(fmt.Sprintf(
		`User-agent: *
Allow: /

Sitemap: https://%s/sitemap.xml
`, ctx["Domain"].(string))), os.ModePerm)
	if err != nil {
		panic(err)
	}

	compressBrotliDir(path.Join(section, "build"))
}

func main() {
	test()

	mailFile, err := os.ReadFile("mail.html")
	if err != nil {
		panic(err)
	}

	styleCSS, styleHash := minifyCSS("style.css")

	templateFile, err := os.ReadFile("template.html")
	if err != nil {
		panic(err)
	}

	t, err := template.New("template").Parse(string(templateFile))
	if err != nil {
		panic(err)
	}
	for _, section := range SECTIONS {
		fmt.Println("Building section", section.name)
		if section.name == "notes" {
			continue
		}

		if _, err := os.Stat(section.name); err != nil {
			if os.IsNotExist(err) {
				panic("Section does not exist:" + section.name)
			}
		}

		// TODO: validate the section exists?
		buildPath := path.Join(section.name, "build")
		err := os.RemoveAll(buildPath)
		if err != nil {
			panic(err)
		}

		err = os.MkdirAll(buildPath, os.ModePerm)
		if err != nil {
			panic(err)
		}

		if err := os.WriteFile(path.Join(buildPath, "style.css"), styleCSS, 0644); err != nil {
			panic(err)
		}

		// Render all templates
		section.ctx["StyleHash"] = styleHash
		section.ctx["Domain"] = "eatonphil.com"
		if section.name != "home" {
			section.ctx["Domain"] = section.name + ".eatonphil.com"
		}
		buildSection(t, section.name, section.ctx, string(mailFile))
	}
}
