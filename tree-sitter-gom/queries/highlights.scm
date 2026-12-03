;; tree-sitter highlight query for Gom.
;;
;; This is intentionally shared by editor integrations.  HTML output uses
;; these standard capture names as CSS classes, while Emacs maps the same
;; classes through its tree-sitter font-lock rules.

;; Comments and literals
(comment) @comment
(string) @string
(raw_string) @string.special
(char_literal) @string
(escape_sequence) @string.escape
(interpolation) @embedded
(int_literal) @number
(float_literal) @number

;; Declarations
(fn_sig name: (ident) @function)
(extern_item name: (_) @function)
(type_decl name: (uident) @type)
(package_decl (ident) @module)
(import_decl (ident) @module)
(let_decl
  (pattern
    (or_pattern
      (ctor_pattern
        (pat_atom (ident) @variable)))))

;; Keywords and builtin functions
["as" "default" "else" "extern" "false" "fn" "for" "go" "if" "ignore"
 "import" "in" "let" "match" "package" "select" "send" "test" "true"
 "try" "type" "with"] @keyword

((ident) @function.builtin
 (#any-of? @function.builtin "assert" "assert_eq" "snapshot" "todo" "not" "show" "compare"))

;; Types, parameter labels, and attributes
(uident) @type
(attribute) @attribute
(app_arg "~" @variable.parameter (ident) @variable.parameter)
(pat_arg "~" @variable.parameter (ident) @variable.parameter)
(arrow_type "~" @variable.parameter (ident) @variable.parameter)
(member_name) @property

;; Operators and punctuation
(pipe_op) @operator
(add_op) @operator
(mul_op) @operator
(rel_op) @operator
["->" "<-" "=" ".." "||" "&&" "|" "~" ":" "@" "."] @operator
["(" ")" "[" "]" "{" "}"] @punctuation.bracket
["," ";"] @punctuation.delimiter
