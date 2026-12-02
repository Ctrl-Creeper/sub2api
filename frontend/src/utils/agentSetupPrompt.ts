// Builds a prompt the user pastes into any coding agent so it writes the
// sub2api client config for them. Built from the same snippets UseKeyModal
// shows, so the two can't drift.

export interface AgentSetupFile {
  path: string
  content: string
  hint?: string
}

export interface AgentSetupPromptOptions {
  client: string
  os?: string
  baseUrl: string
  files: AgentSetupFile[]
  note?: string
  // Extra steps the snippets alone can't express (e.g. downloading a file a config refers to).
  extraSteps?: string[]
}

// UseKeyModal labels shell snippets with these names instead of a file path.
const SHELL_LABELS = new Set(['Terminal', 'PowerShell', 'Command Prompt'])

export function buildAgentSetupPrompt({ client, os, baseUrl, files, note, extraSteps = [] }: AgentSetupPromptOptions): string {
  const hasShell = files.some((f) => SHELL_LABELS.has(f.path))
  const hasConfig = files.some((f) => !SHELL_LABELS.has(f.path))
  const target = os ? `${client} on this machine (${os})` : client

  const steps: string[] = [
    'Before editing any existing file, including shell profiles, back it up once to a new timestamped copy next to it (for example <name>.bak-<YYYYMMDD-HHMMSS>). Never overwrite an earlier backup.'
  ]
  if (hasConfig) {
    steps.push(
      'For each config file below: create it (including parent directories) if it does not exist, otherwise merge the shown settings into it and keep unrelated settings. Merge nested objects and tables key by key (never replace a whole env, provider or [table] block), and keep top-level TOML keys above the first [table] header. Inside the sections or providers shown, make the result match what is shown: remove leftover auth fields (an old token, key or env_key) that the shown config does not set, so an old credential cannot take precedence. Follow the note under a file when it names the real location; entries that share a location go into the same file.'
    )
  }
  if (hasShell) {
    steps.push(
      `For each shell snippet below: if one of the config files in this prompt already sets all of the same variables, skip the snippet, since it is only the session-level alternative, but still remove existing entries for those variables from my shell profiles and user environment so an old value cannot override the config. Otherwise make the variables persistent for my user in that shell (on macOS/Linux your shell profile such as ~/.zshrc or ~/.bashrc; on Windows user environment variables via setx or [Environment]::SetEnvironmentVariable(name, value, 'User'), so editors pick them up too), replacing existing entries for the same variables instead of duplicating them.`
    )
  }
  steps.push(...extraSteps)
  steps.push(
    `Check that ${client} is installed (for example run it with --version). If it is not, tell me how to install it instead of guessing.`,
    'Finish with a short list of the files you changed and anything I still need to do, such as restarting the terminal or the editor.'
  )

  // Keep the modal's order: some snippets refer to "the block above".
  const sections = files.map((f) => {
    const kind = SHELL_LABELS.has(f.path) ? 'Shell snippet' : 'Config file'
    const hint = f.hint ? `Note: ${f.hint}\n` : ''
    return `### ${kind}: ${f.path}\n${hint}\`\`\`\n${f.content}\n\`\`\``
  })

  return [
    `Set up ${target} to use my sub2api API gateway.`,
    '',
    `Gateway: ${baseUrl} (use the exact URLs in the config below; some clients need a /v1 or /v1beta suffix).`,
    'The API key is already in the config below. Treat it as a secret: do not repeat it in your replies, avoid printing files or commands that contain it, and never commit it to a repository. On macOS/Linux, make files that contain it (and their backups) readable only by me (chmod 600).',
    '',
    'Steps:',
    ...steps.map((s, i) => `${i + 1}. ${s}`),
    ...(note ? ['', `Context: ${note}`] : []),
    '',
    sections.join('\n\n')
  ].join('\n')
}
