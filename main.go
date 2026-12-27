package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

var (
	directoryHeader = regexp.MustCompile(`^\s*Directory of (.+?)\s*$`)
	entryLine       = regexp.MustCompile(`(?i)^\s*\d{1,2}/\d{1,2}/\d{2,4}\s+\d{1,2}:\d{2}\s+(?:AM|PM)\s+(<DIR>|[\d,]+)\s+(.+?)\s*$`)
)

type node struct {
	name     string
	isDir    bool
	children map[string]*node
}

func newNode(name string, isDir bool) *node {
	return &node{name: name, isDir: isDir, children: make(map[string]*node)}
}

func (n *node) child(name string, isDir bool) *node {
	key := strings.ToLower(name)
	if child, ok := n.children[key]; ok {
		if isDir {
			child.isDir = true
		}
		return child
	}

	child := newNode(name, isDir)
	n.children[key] = child
	return child
}

func parseListing(reader io.Reader) (*node, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 1024*1024)

	var rootPath string
	var current *node
	root := (*node)(nil)

	for scanner.Scan() {
		line := scanner.Text()
		if match := directoryHeader.FindStringSubmatch(line); match != nil {
			dirPath := cleanDirPath(match[1])
			if rootPath == "" {
				rootPath = dirPath
				root = newNode(rootLabel(rootPath), true)
			}

			relativePath, ok := relativeDirPath(rootPath, dirPath)
			if !ok {
				return nil, fmt.Errorf("directory %q is outside root %q", dirPath, rootPath)
			}
			current = root
			for _, part := range strings.Split(relativePath, `\`) {
				if part != "" {
					current = current.child(part, true)
				}
			}
			continue
		}

		match := entryLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		if current == nil {
			return nil, fmt.Errorf("found a file entry before a directory header")
		}

		name := strings.TrimSpace(match[2])
		if name == "." || name == ".." {
			continue
		}
		current.child(name, strings.EqualFold(match[1], "<DIR>"))
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	if root == nil {
		return nil, fmt.Errorf("input contains no directory headers")
	}
	return root, nil
}

func cleanDirPath(path string) string {
	path = strings.ReplaceAll(path, "/", `\`)
	if len(path) == 3 && path[1] == ':' && path[2] == '\\' {
		return path
	}
	return strings.TrimRight(path, `\`)
}

func relativeDirPath(rootPath, dirPath string) (string, bool) {
	if strings.EqualFold(rootPath, dirPath) {
		return "", true
	}
	prefix := rootPath
	if !strings.HasSuffix(prefix, `\`) {
		prefix += `\`
	}
	if len(dirPath) < len(prefix) || !strings.EqualFold(dirPath[:len(prefix)], prefix) {
		return "", false
	}
	return dirPath[len(prefix):], true
}

func rootLabel(rootPath string) string {
	trimmed := strings.TrimRight(rootPath, `\`)
	if len(trimmed) == 2 && trimmed[1] == ':' {
		return trimmed
	}
	parts := strings.Split(trimmed, `\`)
	return parts[len(parts)-1]
}

func renderTree(root *node) string {
	var output bytes.Buffer
	fmt.Fprintf(&output, "%s/\n", root.name)
	renderChildren(&output, root, "")
	return output.String()
}

func renderChildren(output *bytes.Buffer, parent *node, prefix string) {
	children := make([]*node, 0, len(parent.children))
	for _, child := range parent.children {
		children = append(children, child)
	}
	sort.Slice(children, func(i, j int) bool {
		if children[i].isDir != children[j].isDir {
			return children[i].isDir
		}
		left, right := strings.ToLower(children[i].name), strings.ToLower(children[j].name)
		if left != right {
			return left < right
		}
		return children[i].name < children[j].name
	})

	for i, child := range children {
		last := i == len(children)-1
		branch := "├── "
		nextPrefix := prefix + "│   "
		if last {
			branch = "└── "
			nextPrefix = prefix + "    "
		}
		fmt.Fprintf(output, "%s%s%s", prefix, branch, child.name)
		if child.isDir {
			output.WriteString("/")
		}
		output.WriteByte('\n')
		if child.isDir {
			renderChildren(output, child, nextPrefix)
		}
	}
}

func main() {
	inputPath := flag.String("i", "", "input file produced by dir")
	outputPath := flag.String("o", "", "output tree file")
	flag.Parse()

	if *inputPath == "" || *outputPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	input, err := os.Open(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open input: %v\n", err)
		os.Exit(1)
	}
	defer input.Close()

	root, err := parseListing(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse input: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*outputPath, []byte(renderTree(root)), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write output: %v\n", err)
		os.Exit(1)
	}
}
