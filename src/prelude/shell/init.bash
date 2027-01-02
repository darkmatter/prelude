# shellcheck shell=bash
# shellcheck source-path=SCRIPTDIR
# Interactive lifecycle for shells that source Prelude's generated init.

case "$-" in
  *i*) ;;
  *)
    # Non-interactive. Everything below this guard mutates an interactive shell,
    # so the only work available here is the banner. nix-direnv evaluates the
    # cached shellHook inside .envrc with terminal-visible stderr, so that
    # context is itself a render request. A bare non-interactive source,
    # including lorri's shellHook run inside the Nix builder, stays silent.
    [ -n "${DIRENV_IN_ENVRC-}" ] || return 0
    ;;
esac

# Render the MOTD whenever an activation path asks. Prompt hooks separately
# avoid sourcing an unchanged PRELUDE_INIT on every ordinary prompt.
_prelude_init_show_motd() {
  [ -n "${_PRELUDE_MOTD-}" ] || return 0
  [ -z "${PRELUDE_INIT_QUIET:-}" ] || return 0
  # The prompt trampoline sets this when the loader that exported this
  # environment already rendered the banner for this activation (see the
  # PRELUDE_MOTD_SHOWN export below): install the runtime without
  # painting it a second time.
  [ -z "${_PRELUDE_MOTD_HANDOFF-}" ] || return 0

  "$_PRELUDE_MOTD" >&2 || return 0

  # A loader shell (.envrc under direnv) is not the shell the developer
  # types into, but its render is the one they see. The init path is
  # exported so the `prelude hook` handoff at the first prompt does not
  # paint the banner a second time; motd no longer reads it.
  if [ -n "${DIRENV_IN_ENVRC-}" ] && [ -n "${PRELUDE_INIT-}" ]; then
    export PRELUDE_MOTD_SHOWN=$PRELUDE_INIT
    # direnv omits a key whose value equals the shell's pre-direnv
    # environment, so an inherited copy would never reach DIRENV_DIFF.
    # The pid keeps this value distinct on every load, so it always
    # appears there, where `motd` reads it on a reload; the folder is
    # where the greeting ran (the parent for source_up).
    export PRELUDE_MOTD_GREETED="$$:$PWD"
  fi
}

case "$-" in
  *i*) ;;
  *)
    # This shell is not the one the developer types into, so render only;
    # install no prompt, completion, or shell hooks.
    _prelude_init_show_motd
    unset -f _prelude_init_show_motd
    return 0
    ;;
esac

# The workspace owns its private Bash prompt and completion. Leave the parent
# untouched, and dedupe by init path rather than the legacy per-shell guard so
# leaving and returning to a project can enter it again.
if [ -n "${_PRELUDE_WORKSPACE-}" ]; then
  if [ -z "${BASH_VERSION-}" ] || [ -n "${ZSH_VERSION-}" ]; then
    # Unsupported shells keep the MOTD without consuming the standalone prompt
    # guard: a later workspace-disabled project must still initialize its prompt.
    _prelude_init_show_motd
    if [ -n "${PRELUDE_INIT-}" ]; then
      _PRELUDE_INIT_LOADED=$PRELUDE_INIT
    fi
    unset -f _prelude_init_show_motd
    return 0
  fi
  unset -f _prelude_init_show_motd
  [ -z "${DIRENV_IN_ENVRC-}" ] || return 0
  [ -z "${PRELUDE_WORKSPACE_ACTIVE-}" ] || return 0
  # A skipped entry must remain eligible when a real terminal becomes available.
  [ -t 0 ] && [ -t 1 ] || return 0

  if [ -n "${PRELUDE_INIT-}" ]; then
    [ "$PRELUDE_INIT" != "${_PRELUDE_INIT_LOADED-}" ] || return 0
    # Stamp before entry: returning from the child must not reopen it next prompt.
    _PRELUDE_INIT_LOADED=$PRELUDE_INIT
  fi
  # Starship is the workspace default; consumers who leave the themed prompt
  # disabled keep the fixed prompt on automatic entry.
  if [ "${_PRELUDE_WORKSPACE_STARSHIP-0}" = 1 ]; then
    "$_PRELUDE_WORKSPACE" || :
  else
    "$_PRELUDE_WORKSPACE" --starship=false || :
  fi
  return 0
fi

# Everything below mutates the shell irreversibly (ble.sh attaches, Starship
# installs its hooks, completion registers). Those must happen at most once per
# shell; the MOTD above is deliberately outside this guard so it can re-render.
# Not exported: child shells initialize themselves.
if [ -z "${_PRELUDE_INIT_DONE-}" ]; then
  _PRELUDE_INIT_DONE=1

  if [ "${_PRELUDE_PROMPT_ENABLED-0}" != 1 ]; then
    # MOTD-only build: prelude.prompt is off, so Starship, ble.sh, and
    # completion are deliberately absent from the closure and there is no
    # prompt runtime to install. The MOTD is the entire surface.
    _prelude_init_show_motd
  elif [ -n "${BASH_VERSION-}" ]; then
    # shellcheck source=./catalogue.bash
    . "$_PRELUDE_SHELL_RUNTIME/catalogue.bash"
    # ble.sh's delayed attach runs PROMPT_COMMAND before bash-init returns. If a
    # Prelude prompt trampoline is already installed, identify this init before
    # that attach so the trampoline cannot re-enter it and render twice.
    if [ -n "${PRELUDE_INIT-}" ]; then
      _PRELUDE_INIT_LOADED=$PRELUDE_INIT
    fi
    # bash-init.bash renders the MOTD and then completes ble.sh's delayed attach.
    # shellcheck source=./bash-init.bash
    . "$_PRELUDE_SHELL_RUNTIME/bash-init.bash"
  elif [ -n "${ZSH_VERSION-}" ]; then
    eval "$("$_PRELUDE_STARSHIP" init zsh)"
    _prelude_init_show_motd
  fi
else
  # Re-entry: the shell is already set up, so only the MOTD can change.
  _prelude_init_show_motd
fi
if [ -n "${PRELUDE_INIT-}" ]; then
  _PRELUDE_INIT_LOADED=$PRELUDE_INIT
fi

unset -f _prelude_init_show_motd
