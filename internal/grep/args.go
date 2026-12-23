package grep

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

// parseArgs implements GNU's option grammar: clustered short options, long
// options with = or a following word, options after operands, and --.
func parseArgs(argv []string) (*options, error) {
	o := &options{withName: -1, maxCount: -1, binaryMode: 'b', color: "auto"}
	var operands []string
	i := 0
	next := func(name string) (string, error) {
		if i+1 >= len(argv) {
			return "", fmt.Errorf("option requires an argument -- '%s'", name)
		}
		i++
		return argv[i], nil
	}
	for ; i < len(argv); i++ {
		a := argv[i]
		if a == "--" {
			operands = append(operands, argv[i+1:]...)
			break
		}
		if len(a) > 2 && a[0] == '-' && a[1] == '-' {
			name := a[2:]
			val := ""
			hasVal := false
			if k := strings.IndexByte(name, '='); k >= 0 {
				val, hasVal = name[k+1:], true
				name = name[:k]
			}
			value := func() (string, error) {
				if hasVal {
					return val, nil
				}
				return next(name)
			}
			num := func() (int, error) {
				v, err := value()
				if err != nil {
					return 0, err
				}
				n, err := strconv.Atoi(v)
				if err != nil || n < 0 {
					return 0, fmt.Errorf("invalid context length argument")
				}
				return n, nil
			}
			switch name {
			case "regexp":
				v, err := value()
				if err != nil {
					return nil, err
				}
				o.patterns = append(o.patterns, []byte(v))
				o.hadE = true
			case "ignore-case":
				o.fold = true
			case "invert-match":
				o.invert = true
			case "line-number":
				o.lineNumber = true
			case "count":
				o.count = true
			case "files-with-matches":
				o.withMatch = true
			case "files-without-match":
				o.without = true
			case "only-matching":
				o.onlyMatch = true
			case "word-regexp":
				o.word = true
			case "line-regexp":
				o.wholeLine = true
			case "fixed-strings":
				o.fixed = true
			case "extended-regexp":
				o.extended = true
			case "basic-regexp":
				o.extended, o.perl = false, false
			case "perl-regexp":
				o.perl = true
			case "recursive":
				o.recursive = true
			case "dereference-recursive":
				o.recursive, o.deref = true, true
			case "after-context":
				n, err := num()
				if err != nil {
					return nil, err
				}
				o.after = n
			case "before-context":
				n, err := num()
				if err != nil {
					return nil, err
				}
				o.before = n
			case "context":
				n, err := num()
				if err != nil {
					return nil, err
				}
				o.after, o.before = n, n
			case "max-count":
				v, err := value()
				if err != nil {
					return nil, err
				}
				n, err := strconv.ParseInt(v, 10, 64)
				if err != nil || n < 0 {
					return nil, fmt.Errorf("invalid max count")
				}
				o.maxCount = n
			case "with-filename":
				o.withName = 1
			case "no-filename":
				o.withName = 0
			case "no-messages":
				o.noMessages = true
			case "quiet", "silent":
				o.quiet = true
			case "text":
				o.text, o.binaryMode = true, 't'
			case "binary-files":
				v, err := value()
				if err != nil {
					return nil, err
				}
				switch v {
				case "binary":
					o.binaryMode = 'b'
				case "text":
					o.text, o.binaryMode = true, 't'
				case "without-match":
					o.binaryMode = 'w'
				default:
					return nil, fmt.Errorf("unknown binary-files type")
				}
			case "color", "colour":
				o.colorSet = true
				if hasVal {
					o.color = val
				} else {
					o.color = "auto"
				}
				switch o.color {
				case "always", "yes", "force":
					o.color = "always"
				case "never", "no", "none":
					o.color = "never"
				case "auto", "tty", "if-tty":
					o.color = "auto"
				default:
					return nil, fmt.Errorf("invalid argument %q for --color", o.color)
				}
			case "include":
				v, err := value()
				if err != nil {
					return nil, err
				}
				o.include = append(o.include, v)
			case "exclude":
				v, err := value()
				if err != nil {
					return nil, err
				}
				o.exclude = append(o.exclude, v)
			case "exclude-dir":
				v, err := value()
				if err != nil {
					return nil, err
				}
				o.excludeDir = append(o.excludeDir, v)
			case "no-ignore":
				o.noIgnore = true
			case "help":
				o.help = true
			case "version":
				o.version = true
			default:
				return nil, fmt.Errorf("unrecognized option '--%s'", name)
			}
			continue
		}
		if len(a) > 1 && a[0] == '-' {
			for j := 1; j < len(a); j++ {
				c := a[j]
				arg := func() (string, error) {
					if j+1 < len(a) {
						v := a[j+1:]
						j = len(a)
						return v, nil
					}
					return next(string(c))
				}
				switch c {
				case 'e':
					v, err := arg()
					if err != nil {
						return nil, err
					}
					o.patterns = append(o.patterns, []byte(v))
					o.hadE = true
				case 'i':
					o.fold = true
				case 'v':
					o.invert = true
				case 'n':
					o.lineNumber = true
				case 'c':
					o.count = true
				case 'l':
					o.withMatch = true
				case 'L':
					o.without = true
				case 'o':
					o.onlyMatch = true
				case 'w':
					o.word = true
				case 'x':
					o.wholeLine = true
				case 'F':
					o.fixed = true
				case 'E':
					o.extended = true
				case 'G':
					o.extended, o.perl = false, false
				case 'P':
					o.perl = true
				case 'r':
					o.recursive = true
				case 'R':
					o.recursive, o.deref = true, true
				case 'H':
					o.withName = 1
				case 'h':
					o.withName = 0
				case 's':
					o.noMessages = true
				case 'q':
					o.quiet = true
				case 'a':
					o.text, o.binaryMode = true, 't'
				case 'I':
					o.binaryMode = 'w'
				case 'A', 'B', 'C', 'm':
					v, err := arg()
					if err != nil {
						return nil, err
					}
					n, err := strconv.Atoi(v)
					if err != nil || n < 0 {
						return nil, fmt.Errorf("invalid context length argument")
					}
					switch c {
					case 'A':
						o.after = n
					case 'B':
						o.before = n
					case 'C':
						o.after, o.before = n, n
					case 'm':
						o.maxCount = int64(n)
					}
				case 'd', 'D':
					if _, err := arg(); err != nil {
						return nil, err
					}
				default:
					return nil, fmt.Errorf("invalid option -- '%c'", c)
				}
			}
			continue
		}
		operands = append(operands, a)
	}
	if !o.hadE {
		if len(operands) == 0 {
			return o, fmt.Errorf("no pattern given")
		}
		o.patterns = append(o.patterns, []byte(operands[0]))
		operands = operands[1:]
	}
	o.files = operands
	return o, nil
}

func usage(w io.Writer) {
	fmt.Fprint(w, `Usage: grep [OPTION]... PATTERNS [FILE]...
Search for PATTERNS in each FILE.

  -e, --regexp=PATTERNS     use PATTERNS for matching
  -i, --ignore-case         ignore case distinctions
  -v, --invert-match        select non-matching lines
  -w, --word-regexp         match only whole words
  -x, --line-regexp         match only whole lines
  -c, --count               print only a count of selected lines per FILE
  -l, --files-with-matches  print only names of FILEs with selected lines
  -L, --files-without-match print only names of FILEs with no selected lines
  -o, --only-matching       print only the matched parts of a line
  -n, --line-number         print line number with output lines
  -H, --with-filename       print file name with output lines
  -h, --no-filename         suppress the file name prefix on output
  -r, --recursive           search directories recursively
  -R, --dereference-recursive  likewise, but follow symlinks
  -A, --after-context=NUM   print NUM lines of trailing context
  -B, --before-context=NUM  print NUM lines of leading context
  -C, --context=NUM         print NUM lines of output context
  -m, --max-count=NUM       stop after NUM selected lines per FILE
  -F, --fixed-strings       PATTERNS are strings
  -E, --extended-regexp     PATTERNS are extended regular expressions
  -G, --basic-regexp        PATTERNS are basic regular expressions (default)
  -P, --perl-regexp         PATTERNS are Perl-compatible regular expressions
  -s, --no-messages         suppress error messages
  -q, --quiet, --silent     suppress all normal output
  -a, --text                process a binary file as if it were text
  -I                        process a binary file as if it did not match
      --binary-files=TYPE   TYPE is binary, text or without-match
      --color[=WHEN], --colour[=WHEN]  WHEN is always, never or auto
      --include=GLOB        search only files matching GLOB
      --exclude=GLOB        skip files matching GLOB
      --exclude-dir=GLOB    skip directories matching GLOB
      --no-ignore           do not skip .git, node_modules and similar
      --help                display this help and exit
`)
}
