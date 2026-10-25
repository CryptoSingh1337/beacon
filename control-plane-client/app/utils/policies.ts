function matches(pattern: string, value: string) {
  if (!pattern.includes('*')) {
    return pattern === value
  }
  return pattern === '*' || new RegExp(`^${pattern.replaceAll('*', '[^/]*')}$`).test(value)
}

function covers(pattern: string, resource: string) {
  const segments = resource.split('/')
  for (let length = segments.length; length > 0; length -= 2) {
    if (matches(pattern, segments.slice(0, length).join('/'))) {
      return true
    }
  }
  return false
}

export function allows(statements: Statement[], action: Action, resource: string) {
  const matching = statements.filter(statement => statement.actions.some(pattern => matches(pattern, action))
    && statement.resources.some(pattern => covers(pattern, resource)))
  return matching.some(statement => statement.effect === 'ALLOW') && !matching.some(statement => statement.effect === 'DENY')
}

export function resourceLabel(resource: string, environments: Environment[]) {
  const segments = resource.split('/')
  if (resource === '*') {
    return 'Everything'
  }
  if (segments.length === 2) {
    return 'Whole project'
  }
  if (segments[3] === '*') {
    return 'Every environment'
  }
  return environments.find(environment => environment.key === segments[3])?.name ?? resource
}

export function newStatement(): Statement {
  return { effect: 'ALLOW', actions: [], resources: ['project/*'] }
}

export function copyStatements(statements: Statement[]) {
  return statements.map(statement => ({ ...statement, actions: [...statement.actions], resources: [...statement.resources] }))
}
