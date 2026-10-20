export type TokenKind = 'keyword' | 'identifier' | 'property' | 'string' | 'number' | 'operator' | 'punctuation' | 'comment' | 'prompt' | 'text'

export type CodeLanguage = 'rule' | 'json' | 'shell' | 'go'

export interface Token {
  text: string
  kind: TokenKind
}

type GroupKind = TokenKind | ((word: string) => TokenKind)

const ruleKeywords = new Set(['and', 'or', 'not', 'in', 'one', 'all', 'of'])

const goKeywords = new Set(['package', 'import', 'func', 'return', 'if', 'nil', 'map', 'any', 'var', 'string', 'bool'])

function tokenize(code: string, pattern: RegExp, kinds: GroupKind[]): Token[] {
  return Array.from(code.matchAll(pattern), ([text, ...groups]): Token => {
    const kind = kinds[groups.findIndex(Boolean)] ?? 'text'
    return { text, kind: typeof kind === 'function' ? kind(text) : kind }
  })
}

function tokenizeRule(code: string): Token[] {
  const pattern = /("(?:[^"\\]|\\.)*")|(-?\d+(?:\.\d+)?)|(>=|<=|==|>|<)|([A-Za-z][\w.]*)|([()[\],])|(\s+|.)/g
  return tokenize(code, pattern, ['string', 'number', 'operator', word => ruleKeywords.has(word) ? 'keyword' : 'identifier', 'punctuation'])
}

function tokenizeJson(code: string): Token[] {
  const pattern = /("(?:[^"\\]|\\.)*")(?=\s*:)|("(?:[^"\\]|\\.)*")|(-?\d+(?:\.\d+)?)|(true|false|null)|([{}[\],:])|(\s+|.)/g
  return tokenize(code, pattern, ['property', 'string', 'number', 'keyword', 'punctuation'])
}

function tokenizeShell(code: string): Token[] {
  const pattern = /^(\$ )|('(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*")|((?<=\s)-{1,2}[A-Za-z]+)|(\\$)|(\s+|[^\s'"\\]+|.)/gm
  return code.split(/(?<=\n)/).flatMap(line =>
    line.trimStart().startsWith('{') ? tokenizeJson(line) : tokenize(line, pattern, ['prompt', 'string', 'keyword', 'punctuation'])
  )
}

function tokenizeGo(code: string): Token[] {
  const pattern = /(\/\/.*$)|(`[^`]*`|"(?:[^"\\]|\\.)*")|(\b\d+(?:\.\d+)?\b)|([A-Za-z_]\w*)|(:=|==|[{}()[\],.:])|(\s+|.)/gm
  return tokenize(code, pattern, ['comment', 'string', 'number', word => goKeywords.has(word) ? 'keyword' : 'text', 'punctuation'])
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
