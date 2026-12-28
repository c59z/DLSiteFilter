package dlsite

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

var linkCount = regexp.MustCompile(`[(（]\s*([0-9,]+)\s*[)）]\s*$`)

// 仅统计标签列表中的链接，跳过导航栏、广告和站点页脚。
func decodeCounts(data []byte) (map[string]int, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse genre counts: %w", err)
	}
	counts := make(map[string]int)
	var visit func(*html.Node, bool) error
	visit = func(n *html.Node, inList bool) error {
		if n.Type == html.ElementNode {
			if n.Data == "ul" && slices.Contains(strings.Fields(attribute(n, "class")), "versatility_linklist") {
				inList = true
			}
			if inList && n.Data == "a" {
				u, err := url.Parse(attribute(n, "href"))
				if err != nil {
					return fmt.Errorf("parse genre link: %w", err)
				}
				id, err := normalizeGenre(path.Base(u.Path))
				if err != nil {
					return nil
				}
				var text strings.Builder
				collectText(n, &text)
				match := linkCount.FindStringSubmatch(strings.TrimSpace(text.String()))
				if match == nil {
					return fmt.Errorf("missing count for genre %s", id)
				}
				count, err := strconv.Atoi(strings.ReplaceAll(match[1], ",", ""))
				if err != nil {
					return fmt.Errorf("invalid count for genre %s: %w", id, err)
				}
				counts[id] = count
				return nil
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if err := visit(child, inList); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(doc, false); err != nil {
		return nil, err
	}
	if len(counts) == 0 {
		return nil, fmt.Errorf("no genre counts found")
	}
	return counts, nil
}

func attribute(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func collectText(n *html.Node, b *strings.Builder) {
	if n.Type == html.TextNode {
		b.WriteString(n.Data)
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		collectText(child, b)
	}
}
