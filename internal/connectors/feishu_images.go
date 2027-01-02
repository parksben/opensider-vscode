package connectors

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"opensidervscode/internal/log"
)

const (
	maxFeishuInlineImages  = 10
	maxFeishuImageBytes    = 10 << 20
	feishuImageUploadLimit = 3
	feishuImageUploadWait  = 20 * time.Second
)

var feishuImageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".svg": true, ".bmp": true, ".ico": true, ".heic": true, ".heif": true,
	".tif": true, ".tiff": true, ".avif": true, ".jxl": true,
}

type markdownImageToken struct {
	start int
	end   int
	alt   string
	dest  string
}

type feishuImageUploader func(profile, workspaceRoot, relativePath string) (string, error)

// UploadFeishuImage uploads one validated workspace image and returns the Feishu image_key.
func UploadFeishuImage(profile, workspaceRoot, relativePath string) (string, error) {
	relativePath = strings.TrimSpace(relativePath)
	if relativePath == "" {
		return "", errors.New("image path is required")
	}
	root := strings.TrimSpace(workspaceRoot)
	if root == "" {
		return "", errors.New("workspace root is required")
	}
	arg := "./" + filepath.ToSlash(relativePath)
	out, _, err := runLark(profile, []string{
		"im", "images", "create",
		"--data", `{"image_type":"message"}`,
		"--file", arg,
		"--as", "bot",
		"--format", "json",
	}, larkOptions{timeout: feishuImageUploadWait, dir: root})
	if err != nil {
		return "", err
	}
	parsed, err := parseJSONOutput(out)
	if err != nil {
		return "", err
	}
	key := strings.TrimSpace(findStringDeep(parsed, "image_key", "imageKey"))
	if key == "" {
		return "", errors.New("lark-cli image upload returned no image_key")
	}
	return key, nil
}

func prepareFeishuMarkdown(profile, workspaceRoot, markdown string) string {
	return prepareFeishuMarkdownWithUploader(profile, workspaceRoot, markdown, UploadFeishuImage)
}

func prepareFeishuMarkdownWithUploader(profile, workspaceRoot, markdown string, uploader feishuImageUploader) string {
	if strings.TrimSpace(markdown) == "" {
		return markdown
	}
	tokens := scanMarkdownImages(markdown)
	if len(tokens) == 0 {
		return markdown
	}
	root := strings.TrimSpace(workspaceRoot)
	type candidate struct {
		tokenIndex int
		relative   string
		key        string
		useImage   bool
	}
	candidates := make([]*candidate, 0, len(tokens))
	unique := make([]string, 0, len(tokens))
	uniqueIndex := map[string]int{}
	for index, token := range tokens {
		relative, ok := parseWorkspaceImageReference(token.dest)
		if !ok {
			continue
		}
		item := &candidate{tokenIndex: index, relative: relative}
		candidates = append(candidates, item)
		if _, seen := uniqueIndex[relative]; seen {
			continue
		}
		if len(unique) >= maxFeishuInlineImages {
			continue
		}
		if _, err := validateFeishuImageFile(root, relative); err != nil {
			continue
		}
		uniqueIndex[relative] = len(unique)
		unique = append(unique, relative)
	}
	keys := make([]string, len(unique))
	errs := make([]error, len(unique))
	if uploader != nil && len(unique) > 0 {
		sem := make(chan struct{}, feishuImageUploadLimit)
		var wg sync.WaitGroup
		for index, relative := range unique {
			index, relative := index, relative
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				keys[index], errs[index] = uploader(profile, root, relative)
			}()
		}
		wg.Wait()
	}
	for _, err := range errs {
		if err != nil {
			log.Log("connectors: feishu image upload failed: " + err.Error())
		}
	}
	for _, item := range candidates {
		index, ok := uniqueIndex[item.relative]
		if ok && index < len(keys) && strings.TrimSpace(keys[index]) != "" && errs[index] == nil {
			item.key = strings.TrimSpace(keys[index])
			item.useImage = true
		}
	}
	replacements := map[int]string{}
	for _, item := range candidates {
		if item.useImage {
			replacements[item.tokenIndex] = "![" + tokens[item.tokenIndex].alt + "](" + item.key + ")"
		} else {
			replacements[item.tokenIndex] = fallbackImageAlt(tokens[item.tokenIndex].alt)
		}
	}
	if len(replacements) == 0 {
		return markdown
	}
	var out strings.Builder
	prev := 0
	for index, token := range tokens {
		replacement, changed := replacements[index]
		if !changed {
			continue
		}
		out.WriteString(markdown[prev:token.start])
		out.WriteString(replacement)
		prev = token.end
	}
	out.WriteString(markdown[prev:])
	return out.String()
}

func fallbackImageAlt(alt string) string {
	return alt
}

func scanMarkdownImages(markdown string) []markdownImageToken {
	var tokens []markdownImageToken
	inFence := false
	var fenceChar byte
	fenceLen := 0
	for offset := 0; offset < len(markdown); {
		lineStart := offset
		lineEnd := strings.IndexByte(markdown[offset:], '\n')
		if lineEnd < 0 {
			lineEnd = len(markdown)
		} else {
			lineEnd += offset
		}
		line := markdown[lineStart:lineEnd]
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if !inFence {
			if ch, length, ok := markdownFence(trimmed); ok {
				inFence = true
				fenceChar = ch
				fenceLen = length
			} else {
				scanInlineMarkdownImages(line, lineStart, &tokens)
			}
		} else if ch, length, ok := markdownFence(trimmed); ok && ch == fenceChar && length >= fenceLen && strings.Trim(strings.TrimSpace(strings.TrimSuffix(line, "\r")), string(ch)) == "" {
			inFence = false
		}
		if lineEnd == len(markdown) {
			break
		}
		offset = lineEnd + 1
	}
	return tokens
}

func markdownFence(trimmed string) (byte, int, bool) {
	if len(trimmed) < 3 || (trimmed[0] != '`' && trimmed[0] != '~') {
		return 0, 0, false
	}
	ch := trimmed[0]
	length := 0
	for length < len(trimmed) && trimmed[length] == ch {
		length++
	}
	if length < 3 {
		return 0, 0, false
	}
	return ch, length, true
}

func scanInlineMarkdownImages(line string, base int, tokens *[]markdownImageToken) {
	for pos := 0; pos < len(line); {
		if line[pos] == '`' {
			run := 1
			for pos+run < len(line) && line[pos+run] == '`' {
				run++
			}
			closeAt := strings.Index(line[pos+run:], strings.Repeat("`", run))
			if closeAt >= 0 {
				pos += run + closeAt + run
				continue
			}
			pos += run
			continue
		}
		if line[pos] != '!' || pos+1 >= len(line) || line[pos+1] != '[' {
			pos++
			continue
		}
		altEnd := -1
		for j := pos + 2; j < len(line); j++ {
			if line[j] == '\\' {
				j++
				continue
			}
			if line[j] == ']' {
				altEnd = j
				break
			}
		}
		if altEnd < 0 || altEnd+1 >= len(line) || line[altEnd+1] != '(' {
			pos++
			continue
		}
		closeParen := markdownImageCloseParen(line, altEnd+2)
		if closeParen < 0 {
			pos++
			continue
		}
		inner := line[altEnd+2 : closeParen]
		dest := markdownImageDestination(inner)
		if dest != "" {
			*tokens = append(*tokens, markdownImageToken{
				start: base + pos,
				end:   base + closeParen + 1,
				alt:   line[pos+2 : altEnd],
				dest:  dest,
			})
		}
		pos = closeParen + 1
	}
}

func markdownImageCloseParen(line string, start int) int {
	if start > len(line) {
		return -1
	}
	depth := 1
	for i := start; i < len(line); i++ {
		if line[i] == '\\' {
			i++
			continue
		}
		switch line[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func markdownImageDestination(inner string) string {
	text := strings.TrimSpace(inner)
	if text == "" {
		return ""
	}
	if strings.HasPrefix(text, "<") {
		if end := strings.IndexByte(text, '>'); end > 0 {
			return text[1:end]
		}
	}
	if fields := strings.Fields(text); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

func parseWorkspaceImageReference(dest string) (string, bool) {
	raw := strings.TrimSpace(dest)
	if raw == "" || strings.HasPrefix(raw, "//") || hasURIScheme(raw) {
		return "", false
	}
	if cut := strings.IndexAny(raw, "?#"); cut >= 0 {
		raw = raw[:cut]
	}
	decoded, err := url.PathUnescape(raw)
	if err != nil {
		return "", false
	}
	decoded = strings.ReplaceAll(decoded, "\\", "/")
	for strings.HasPrefix(decoded, "./") {
		decoded = decoded[2:]
	}
	if decoded == "" || strings.HasPrefix(decoded, "/") || hasWindowsDrivePrefix(decoded) {
		return "", false
	}
	rawParts := strings.Split(decoded, "/")
	for _, part := range rawParts {
		if part == ".." {
			return "", false
		}
	}
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		if part != "" && part != "." {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "", false
	}
	relative := strings.Join(parts, "/")
	lower := strings.ToLower(relative)
	inOutputs := strings.HasPrefix(lower, "outputs/") && len(parts) >= 2
	inScreenshots := strings.HasPrefix(lower, "browser/screenshots/") && len(parts) >= 3
	if !inOutputs && !inScreenshots {
		return "", false
	}
	if !feishuImageExts[strings.ToLower(filepath.Ext(relative))] {
		return "", false
	}
	return relative, true
}

func hasURIScheme(value string) bool {
	if len(value) < 2 || !isASCIIAlpha(value[0]) {
		return false
	}
	for i := 1; i < len(value); i++ {
		c := value[i]
		if c == ':' {
			return true
		}
		if !isASCIIAlpha(c) && !(c >= '0' && c <= '9') && c != '+' && c != '-' && c != '.' {
			return false
		}
	}
	return false
}

func isASCIIAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func hasWindowsDrivePrefix(value string) bool {
	return len(value) >= 2 && isASCIIAlpha(value[0]) && value[1] == ':'
}

func validateFeishuImageFile(workspaceRoot, relativePath string) (string, error) {
	root := strings.TrimSpace(workspaceRoot)
	if root == "" {
		return "", errors.New("workspace root is empty")
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	realRoot, err := filepath.EvalSymlinks(absoluteRoot)
	if err != nil {
		return "", err
	}
	lower := strings.ToLower(relativePath)
	var allowedDir string
	switch {
	case strings.HasPrefix(lower, "outputs/"):
		allowedDir = filepath.Join(realRoot, "outputs")
	case strings.HasPrefix(lower, "browser/screenshots/"):
		allowedDir = filepath.Join(realRoot, "browser", "screenshots")
	default:
		return "", errors.New("image path is outside workspace outputs")
	}
	realAllowed, err := filepath.EvalSymlinks(allowedDir)
	if err != nil {
		return "", err
	}
	if !pathWithinRoot(realRoot, realAllowed) {
		return "", errors.New("image directory escapes workspace")
	}
	realFile, err := filepath.EvalSymlinks(filepath.Join(realRoot, filepath.FromSlash(relativePath)))
	if err != nil {
		return "", err
	}
	if !pathWithinRoot(realAllowed, realFile) {
		return "", errors.New("image path escapes workspace")
	}
	info, err := os.Stat(realFile)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("image is not a regular file")
	}
	if info.Size() <= 0 {
		return "", errors.New("image is empty")
	}
	if info.Size() > maxFeishuImageBytes {
		return "", errors.New("image is larger than 10 MB")
	}
	return realFile, nil
}

func pathWithinRoot(root, file string) bool {
	rel, err := filepath.Rel(root, file)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}
	return true
}
