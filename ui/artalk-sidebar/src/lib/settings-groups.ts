import type { MessageKey } from './i18n'
import type { OptionNode } from './settings-option'

/**
 * 管理端只做展示分组：`artalk.yml` 已经是分组布局（server / storage /
 * site / content / security / notify / auth），这里决定组的顺序和标题。
 *
 * 独立页面接管的段不在这里重复：
 * - `security` 在「安全防护」页面；
 * - `site.console` 与 `site.captcha` 在「站点配置」页面；
 * - `auth.admin_users` 是对象数组，通用编辑器不展示。
 */
export const HIDDEN_SETTINGS_ROOTS = new Set(['security'])

interface GroupDefinition {
  id: string
  titleKey: MessageKey
  roots: string[]
}

/** 先放最常改的站点与内容，再放通知、账号，最后是存储和运行环境。 */
const GROUP_DEFINITIONS: GroupDefinition[] = [
  { id: 'site', titleKey: 'settingsGroupSite', roots: ['site'] },
  { id: 'content', titleKey: 'settingsGroupContent', roots: ['content'] },
  { id: 'notify', titleKey: 'settingsGroupNotify', roots: ['notify'] },
  { id: 'auth', titleKey: 'settingsGroupAuth', roots: ['auth'] },
  { id: 'storage', titleKey: 'settingsGroupStorage', roots: ['storage'] },
  { id: 'runtime', titleKey: 'settingsGroupRuntime', roots: ['server'] },
]

export interface SettingsGroup {
  id: string
  titleKey: MessageKey
  nodes: OptionNode[]
}

export function buildSettingsGroups(tree: OptionNode): SettingsGroup[] {
  const visible = (tree.items ?? []).filter((node) => !HIDDEN_SETTINGS_ROOTS.has(node.name))
  const byName = new Map(visible.map((node) => [node.name, node]))
  const assigned = new Set<string>()

  const groups = GROUP_DEFINITIONS.map((definition) => {
    const nodes = definition.roots.flatMap((name) => {
      const node = byName.get(name)
      if (!node) return []
      assigned.add(name)
      return [node]
    })
    return { id: definition.id, titleKey: definition.titleKey, nodes }
  }).filter((group) => group.nodes.length > 0)

  // 上游将来新增的顶层段仍然可见，不会因为分组表没更新而消失。
  const remaining = visible.filter((node) => !assigned.has(node.name))
  if (remaining.length > 0) {
    groups.push({ id: 'other', titleKey: 'settingsGroupOther', nodes: remaining })
  }

  return groups
}
