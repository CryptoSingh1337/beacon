export const attributeTypeItems = [
  { label: 'String', value: 'STRING' },
  { label: 'Number', value: 'NUMBER' },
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

export function attributeGroup(path: string) {
  return path.split('.')[0]!
}

function mentions(expression: string, path: string) {
  return new RegExp(`(?<![\\w.])${path.replaceAll('.', '\\.')}(?![\\w.])`).test(expression)
}

function sampleValue(attribute: ContextAttribute) {
  const first = attribute.allowed_values?.[0]
  switch (attribute.type) {
    case 'STRING':
      return first ?? ''
    case 'NUMBER':
      return 0
    case 'STRING_LIST':
      return first ? [first] : []
    case 'NUMBER_LIST':
      return []
  }
}

export function sampleData(attributes: ContextAttribute[], expressions: string[]) {
  const sample: Record<string, unknown> = {}
  for (const attribute of attributes) {
    if (!expressions.some(expression => mentions(expression, attribute.path))) {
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
