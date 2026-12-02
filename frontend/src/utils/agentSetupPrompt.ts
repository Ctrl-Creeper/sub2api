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
}

// UseKeyModal labels shell snippets with these names instead of a file path.
const SHELL_LABELS = new Set(['Terminal', 'PowerShell', 'Command Prompt'])

export function buildAgentSetupPrompt({ client, os, baseUrl, files, note }: AgentSetupPromptOptions): string {
  const shells = files.filter((f) => SHELL_LABELS.has(f.path))
  const configs = files.filter((f) => !SHELL_LABELS.has(f.path))
  const target = os ? `${client} on this ${os} machine` : client

  const steps: string[] = []
  if (configs.length) {
    steps.push(
      'For each config file below: if it already exists, back it up first (copy it to <name>.bak), then merge the shown settings into it and keep unrelated settings. Otherwise create it, including parent directories. Follow the note under a file when it names the real location.'
    )
  }
  if (shells.length) {
    steps.push(
      'For each shell snippet below: make these environment variables persistent for my user in that shell (for example ~/.zshrc or ~/.bashrc on macOS/Linux, setx for Windows CMD, $PROFILE for PowerShell). Replace existing entries for the same variables instead of duplicating them.'
    )
  }
  steps.push(
    `Check that ${client} is installed (for example run it with --version). If it is not, tell me how to install it instead of guessing.`,
    'Finish with a short list of the files you changed and anything I still need to do, such as restarting the terminal or the editor.'
  )

  const sections = [...configs, ...shells].map((f) => {
    const kind = SHELL_LABELS.has(f.path) ? 'Shell snippet' : 'Config file'
    const hint = f.hint ? `Note: ${f.hint}\n` : ''
    return `### ${kind}: ${f.path}\n${hint}\`\`\`\n${f.content}\n\`\`\``
  })

  return [
    `Set up ${target} to use my sub2api API gateway.`,
    '',
    `Endpoint: ${baseUrl}`,
    'The API key is already in the config below. Treat it as a secret: do not repeat it in your replies and never commit it to a repository.',
    '',
    'Steps:',
    ...steps.map((s, i) => `${i + 1}. ${s}`),
    ...(note ? ['', `Context: ${note}`] : []),
    '',
    ...sections.join('\n\n').split('\n')
  ].join('\n')
}
