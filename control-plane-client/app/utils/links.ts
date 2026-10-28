const repository = 'https://github.com/CryptoSingh1337/beacon'

export const repoLinks = {
  repository,
  gettingStarted: `${repository}#running-locally`,
  ruleLanguage: `${repository}#rule-language`,
  grammar: `${repository}/blob/master/evaluation-engine/internal/parser/Rule.g4`,
  benchmarks: `${repository}/blob/master/evaluation-engine/benchmark/report.md`,
  evaluationEngine: `${repository}/tree/master/evaluation-engine`,
  issues: `${repository}/issues`,
  roadmap: `${repository}/blob/master/docs/roadmap.md`
}

export const sectionLinks = [
  { label: 'How it works', to: '/#how-it-works', active: false },
  { label: 'Rule language', to: '/#rules', active: false },
  { label: 'Features', to: '/#features', active: false },
  { label: 'Roadmap', to: '/#roadmap', active: false }
]
