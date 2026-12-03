package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Kass-Lopes/kurl/cmd/banner"
)

var extensions = []string{"js", "txt", "json", "php", "aspx"}

var (
	reHrefSrc = regexp.MustCompile(`(?i)(?:href|src|action|data-src)\s*=\s*["']([^"']+)["']`)
	reAbsURL  = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
)

func main() {
	var (
		domain  = flag.String("d", "", "URL alvo (ex: https://google.com)")
		outName = flag.String("o", "", "nome base do arquivo de saída (ex: nome.txt)")
		depth   = flag.Int("depth", 0, "profundidade de rastreamento (0 = só a página inicial)")
		timeout = flag.Int("timeout", 20, "timeout por requisição em segundos")
		userAgent = flag.String("A", "Mozilla/5.0 (compatible; kurl/1.0)", "User-Agent das requisições")
	)
	flag.Parse()

	banner.PrintBanner()

	if *domain == "" || *outName == "" {
		fmt.Fprintln(os.Stderr, "uso: kurl -d https://exemplo.com -o nome.txt [-A \"User-Agent\"]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	if err := run(*domain, *outName, *depth, *timeout, *userAgent); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run(target, outName string, depth, timeoutSec int, userAgent string) error {
	baseURL, err := url.Parse(target)
	if err != nil {
		return fmt.Errorf("URL inválida: %w", err)
	}

	client := &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	found := make(map[string]map[string]struct{})
	for _, e := range extensions {
		found[e] = make(map[string]struct{})
	}
	outros := make(map[string]struct{})

	visited := make(map[string]struct{})
	queue := []string{target}
	var mu sync.Mutex

	fmt.Printf("[*] Alvo: %s\n", target)
	fmt.Printf("[*] Profundidade: %d\n", depth)

	for level := 0; level <= depth; level++ {
		if len(queue) == 0 {
			break
		}
		var next []string
		for _, page := range queue {
			mu.Lock()
			if _, ok := visited[page]; ok {
				mu.Unlock()
				continue
			}
			visited[page] = struct{}{}
			mu.Unlock()

			fmt.Printf("[*] Buscando: %s\n", page)
			body, err := fetch(client, page, userAgent)
			if err != nil {
				fmt.Printf("    [!] falha: %v\n", err)
				continue
			}

			for _, raw := range extractLinks(body) {
				abs := resolve(baseURL, raw)
				if abs == "" {
					continue
				}
				u, err := url.Parse(abs)
				if err != nil {
					continue
				}
				ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(u.Path)), ".")

				if isSupported(ext) {
    			found[ext][abs] = struct{}{}
				} else {
    			if (u.Scheme == "http" || u.Scheme == "https") && !isStaticAsset(u.Path) {
        		outros[abs] = struct{}{}
    			}
    			if level < depth && u.Host == baseURL.Host && !isStaticAsset(u.Path) {
        		next = append(next, abs)
    			}
				}
			}
		}
		queue = dedupe(next)
	}

	prefix := strings.TrimSuffix(outName, filepath.Ext(outName))
	outExt := strings.TrimPrefix(filepath.Ext(outName), ".")
	if outExt == "" {
		outExt = "txt"
	}

	total := 0
	for _, ext := range extensions {
		if len(found[ext]) == 0 {
			continue
		}
		total += len(found[ext])
		fileName := fmt.Sprintf("%s-%s.%s", prefix, ext, outExt)
		if err := writeLines(fileName, found[ext]); err != nil {
			return err
		}
	}

	if len(outros) > 0 {
		total += len(outros)
		fileName := fmt.Sprintf("%s-outros.%s", prefix, outExt)
		if err := writeLines(fileName, outros); err != nil {
			return err
		}
	}

	if total == 0 {
		fmt.Println("[i] Nenhum link encontrado. Nenhum arquivo criado.")
		return nil
	}

	fmt.Printf("[✓] Concluído: %d links no total.\n", total)
	return nil
}

func writeLines(fileName string, set map[string]struct{}) error {
	f, err := os.Create(fileName)
	if err != nil {
		return fmt.Errorf("erro ao criar %s: %w", fileName, err)
	}
	defer f.Close()

	links := make([]string, 0, len(set))
	for l := range set {
		links = append(links, l)
	}
	sort.Strings(links)
	for _, l := range links {
		fmt.Fprintln(f, l)
	}
	fmt.Printf("[+] %s -> %d links\n", fileName, len(links))
	return nil
}

func fetch(client *http.Client, u string, userAgent string) (string, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; kurl/1.0)")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func extractLinks(body string) []string {
	var out []string
	for _, m := range reHrefSrc.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	for _, m := range reAbsURL.FindAllString(body, -1) {
		out = append(out, m)
	}
	return out
}

func resolve(base *url.URL, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(ref, "#") ||
		strings.HasPrefix(ref, "javascript:") || strings.HasPrefix(ref, "mailto:") {
		return ""
	}
	r, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	return base.ResolveReference(r).String()
}

func isSupported(ext string) bool {
	for _, e := range extensions {
		if e == ext {
			return true
		}
	}
	return false
}

func isStaticAsset(p string) bool {
	lower := strings.ToLower(p)
	ignorar := []string{
		".css", ".png", ".jpg", ".jpeg",
		".gif", ".svg", ".ico",
		".woff", ".woff2", ".ttf",
	}
	for _, s := range ignorar {
		if strings.HasSuffix(lower, s) {
			return true
		}
	}
	return false
}

func dedupe(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	var out []string
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}