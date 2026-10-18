export type TokenKind = 'keyword' | 'identifier' | 'property' | 'string' | 'number' | 'operator' | 'punctuation' | 'comment' | 'prompt' | 'text'

export type CodeLanguage = 'rule' | 'json' | 'shell' | 'go'

export interface Token {
  text: string
  kind: TokenKind
}

const ruleKeywords = new Set(['and', 'or', 'not', 'in', 'one', 'all', 'of'])

const goKeywords = new Set(['package', 'import', 'func', 'return', 'if', 'nil', 'map', 'any', 'var', 'string', 'bool'])

function tokenizeRule(code: string): Token[] {
  const pattern = /("(?:[^"\\]|\\.)*")|(-?\d+(?:\.\d+)?)|(>=|<=|==|>|<)|([A-Za-z][\w.]*)|([()[\],])|(\s+|.)/g

  return Array.from(code.matchAll(pattern), ([text, string, number, operator, word, punctuation]): Token => {
    if (string) return { text, kind: 'string' }
    if (number) return { text, kind: 'number' }
    if (operator) return { text, kind: 'operator' }
    if (word) return { text, kind: ruleKeywords.has(word) ? 'keyword' : 'identifier' }
    if (punctuation) return { text, kind: 'punctuation' }
    return { text, kind: 'text' }
  })
}

function tokenizeJson(code: string): Token[] {
  const pattern = /("(?:[^"\\]|\\.)*")(?=\s*:)|("(?:[^"\\]|\\.)*")|(-?\d+(?:\.\d+)?)|(true|false|null)|([{}[\],:])|(\s+|.)/g

  return Array.from(code.matchAll(pattern), ([text, property, string, number, literal, punctuation]): Token => {
    if (property) return { text, kind: 'property' }
    if (string) return { text, kind: 'string' }
    if (number) return { text, kind: 'number' }
    if (literal) return { text, kind: 'keyword' }
    if (punctuation) return { text, kind: 'punctuation' }
    return { text, kind: 'text' }
  })
}

function tokenizeShell(code: string): Token[] {
  const pattern = /^(\$ )|('(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*")|((?<=\s)-{1,2}[A-Za-z]+)|(\\$)|(\s+|[^\s'"\\]+|.)/gm

  return code.split(/(?<=\n)/).flatMap((line) => {
    if (line.trimStart().startsWith('{')) return tokenizeJson(line)

    return Array.from(line.matchAll(pattern), ([text, prompt, string, flag, continuation]): Token => {
      if (prompt) return { text, kind: 'prompt' }
      if (string) return { text, kind: 'string' }
      if (flag) return { text, kind: 'keyword' }
      if (continuation) return { text, kind: 'punctuation' }
      return { text, kind: 'text' }
    })
  })
}

function tokenizeGo(code: string): Token[] {
  const pattern = /(\/\/.*$)|(`[^`]*`|"(?:[^"\\]|\\.)*")|(\b\d+(?:\.\d+)?\b)|([A-Za-z_]\w*)|(:=|==|[{}()[\],.:])|(\s+|.)/gm

  return Array.from(code.matchAll(pattern), ([text, comment, string, number, word, punctuation]): Token => {
    if (comment) return { text, kind: 'comment' }
    if (string) return { text, kind: 'string' }
    if (number) return { text, kind: 'number' }
    if (word) return { text, kind: goKeywords.has(word) ? 'keyword' : 'text' }
    if (punctuation) return { text, kind: 'punctuation' }
    return { text, kind: 'text' }
  })
}

const tokenizers: Record<CodeLanguage, (code: string) => Token[]> = {
  rule: tokenizeRule,
  json: tokenizeJson,
  shell: tokenizeShell,
  go: tokenizeGo
}

export function highlight(code: string, language: CodeLanguage): Token[] {
  return tokenizers[language](code)
}
