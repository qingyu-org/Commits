import { describe, expect, it } from 'vitest'
import type { OptionNode } from './settings-option'
import { buildSettingsGroups } from './settings-groups'

function root(name: string, hasChildren = true): OptionNode {
  return {
    name,
    path: name,
    title: name,
    level: 1,
    type: hasChildren ? 'object' : 'string',
    items: hasChildren
      ? [{ name: 'enabled', path: `${name}.enabled`, title: 'Enabled', level: 2, type: 'boolean' }]
      : undefined,
  }
}

function tree(...nodes: OptionNode[]): OptionNode {
  return { name: '', path: '', title: '', level: 0, type: 'object', items: nodes }
}

describe('buildSettingsGroups', () => {
  it('groups the canonical YAML sections in a stable, readable order', () => {
    const groups = buildSettingsGroups(
      tree(
        root('server'),
        root('storage'),
        root('site'),
        root('content'),
        root('auth'),
        root('notify'),
      ),
    )

    expect(groups.map((group) => group.id)).toEqual([
      'site',
      'content',
      'notify',
      'auth',
      'storage',
      'runtime',
    ])
    expect(groups[0].nodes.map((node) => node.name)).toEqual(['site'])
    expect(groups[5].nodes.map((node) => node.name)).toEqual(['server'])
  })

  it('keeps sections handled by a dedicated page out of the generic editor', () => {
    const groups = buildSettingsGroups(tree(root('security'), root('site'), root('server')))

    const shown = groups.flatMap((group) => group.nodes.map((node) => node.name))
    expect(shown).not.toContain('security')
    expect(shown).toContain('site')
    expect(shown).toContain('server')
  })

  it('puts an upstream root it does not know yet under Other', () => {
    const groups = buildSettingsGroups(tree(root('server'), root('brand_new_feature')))

    const other = groups.find((group) => group.id === 'other')
    expect(other?.nodes.map((node) => node.name)).toEqual(['brand_new_feature'])
  })

  it('drops empty groups instead of showing blank pages', () => {
    const groups = buildSettingsGroups(tree(root('storage')))

    expect(groups.map((group) => group.id)).toEqual(['storage'])
  })
})
