/**
 * List of sensitive config paths.
 *
 * (which should be hidden in the UI)
 */
export const SensitiveConfigPaths = [
  'server.app_key',
  'notify.admin.ding_talk.secret',
  'notify.admin.line.channel_access_token',
  'notify.admin.line.channel_secret',
  'notify.admin.lark.webhook_url',
  'notify.admin.slack.oauth_token',
  'notify.admin.telegram.api_token',
  'notify.admin.webhook.url',
  'notify.admin.wecom.webhook_url',
  'notify.admin.bark.server',
  'auth.apple.client_secret',
  'auth.auth0.client_secret',
  'auth.discord.client_secret',
  'auth.facebook.client_secret',
  'auth.gitea.client_secret',
  'auth.github.client_secret',
  'auth.gitlab.client_secret',
  'auth.google.client_secret',
  'auth.generic.client_secret',
  'auth.line.client_secret',
  'auth.mastodon.client_secret',
  'auth.microsoft.client_secret',
  'auth.okta.client_secret',
  'auth.patreon.client_secret',
  'auth.slack.client_secret',
  'auth.tiktok.client_secret',
  'auth.twitter.client_secret',
  'auth.wechat.client_secret',
  'auth.steam.api_key',
  'site.captcha.capjs.secret_key',
  'site.captcha.geetest.captcha_key',
  'site.captcha.hcaptcha.secret_key',
  'site.captcha.recaptcha.secret_key',
  'site.captcha.turnstile.secret_key',
  'storage.db.password',
  'notify.mail.ali_dm.access_key_secret',
  'notify.mail.smtp.password',
  'content.moderation.ai.api_key',
]

export function isSensitiveConfigPath(path: string) {
  return SensitiveConfigPaths.includes(path)
}
