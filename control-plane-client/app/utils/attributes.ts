export const attributeTypeItems = [
  { label: 'String', value: 'STRING' },
  { label: 'Number', value: 'NUMBER' },
  { label: 'Boolean', value: 'BOOLEAN' },
  { label: 'String list', value: 'STRING_LIST' },
  { label: 'Number list', value: 'NUMBER_LIST' }
] satisfies { label: string, value: AttributeType }[]

export function attributeTypeLabel(type: AttributeType) {
  return attributeTypeItems.find(item => item.value === type)?.label ?? type
}

export function canHaveAllowedValues(type: AttributeType) {
  return type === 'STRING' || type === 'STRING_LIST'
}

export function canBeIdentifier(type: AttributeType) {
  return type === 'STRING' || type === 'NUMBER'
}

function sampleValue(attribute: ContextAttribute) {
  const first = attribute.allowed_values?.[0]
  switch (attribute.type) {
    case 'STRING':
      return first ?? ''
    case 'NUMBER':
      return 0
    case 'BOOLEAN':
      return false
    case 'STRING_LIST':
      return first ? [first] : []
    case 'NUMBER_LIST':
      return []
  }
}

export function sampleData(attributes: ContextAttribute[], expressions: string[]) {
  const used = new Set(expressions
    .flatMap(expression => highlight(expression, 'rule'))
    .filter(token => token.kind === 'identifier')
    .map(token => token.text))
  const sample: Record<string, unknown> = {}
  for (const attribute of attributes) {
    if (!used.has(attribute.path)) {
      continue
    }
    const segments = attribute.path.split('.')
    const name = segments.pop()!
    let parent = sample
    for (const segment of segments) {
      parent[segment] ??= {}
      parent = parent[segment] as Record<string, unknown>
    }
    parent[name] = sampleValue(attribute)
  }
  return sample
}
