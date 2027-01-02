# prelude.motd.* options — the static devshell welcome banner.
{
  lib,
  config,
  ...
}: let
  defaults = import ../defaults.nix;
  t = import ../option-types.nix {inherit lib;};

  # Universal welcome copy. Name the configured project, and only mention the
  # launcher, docs viewer, and workspace hotkeys that this evaluation actually
  # enables; a consumer who omits description.text never gets a stale promise.
  descriptionText = let
    # Some option-only evaluations (docs, fixtures) include this module without
    # the sibling component options; absence means disabled, not an error.
    menu = (config.prelude.menu or {}).enable or false;
    docs = ((config.prelude.docs or {}).pages or []) != [];
    workspace = (config.prelude.workspace or {}).enable or false;
    paragraphs =
      [
        (defaults.motdWelcome (config.prelude.project or defaults.project))
      ]
      ++ lib.optional menu ''
        The primary commands are shown below. The rest are available in the
        launcher (`x`), where every command also runs as `x <cmd>` with Tab
        completion.
      ''
      ++ lib.optional docs "Open the project documentation with `docs`."
      ++ lib.optional (workspace && menu && docs) ''
        In the workspace, Alt+X toggles the command menu and Alt+D the
        documentation.
      ''
      ++ lib.optional (workspace && menu && !docs) ''
        In the workspace, Alt+X toggles the command menu.
      ''
      ++ lib.optional (workspace && docs && !menu) ''
        In the workspace, Alt+D toggles the documentation.
      '';
  in
    lib.concatStringsSep "\n\n" (map lib.trim paragraphs);

  # One {label, url} terminal hyperlink; shared by `links` and
  # `header.statusHint.links`.
  linkType = lib.types.submodule {
    options = {
      label = lib.mkOption {
        type = lib.types.str;
        description = "Visible text for the terminal hyperlink.";
      };
      url = lib.mkOption {
        type = lib.types.str;
        description = "Hyperlink target emitted as an OSC 8 terminal link.";
      };
    };
  };
in {
  options.prelude.motd = {
    enable = lib.mkEnableOption "devshell MOTD banner";

    title = lib.mkOption {
      default = {};
      description = "MOTD title content and fallback wordmark presentation.";
      type = lib.types.submodule {
        options = {
          text = lib.mkOption {
            type = lib.types.nullOr lib.types.path;
            default = defaults.motd.title.text;
            description = "Checked-in multiline title file; null uses the project-name wordmark.";
            example = lib.literalExpression "./title.txt";
          };
          align = lib.mkOption {
            type = t.alignType;
            default = defaults.motd.title.align;
            description = "Horizontal alignment of custom title lines within the MOTD card.";
          };
          style = lib.mkOption {
            type = lib.types.enum [
              "plain"
              "spine"
              "bracketed"
              "label"
              "inline"
              "inverted"
            ];
            default = defaults.motd.title.style;
            description = "Project-name wordmark treatment used when title.text is null.";
          };
        };
      };
    };

    background = lib.mkOption {
      type = t.terminalBgType;
      default = defaults.motd.background;
      description = ''
        Card background fill: true uses the theme `bg` token, a color,
        `{ relative = ±n; }` relative to the terminal background, or
        `{ blend = n; }` blending from the terminal toward theme `bg` (0..1).
        Detection failure uses theme bg.
      '';
      example = {
        relative = -0.05;
      };
    };

    border = lib.mkOption {
      type = lib.types.bool;
      default = defaults.motd.border;
      description = "Draw a rounded frame around the MOTD block.";
    };

    clearScreen = lib.mkOption {
      type = lib.types.bool;
      default = defaults.motd.clearScreen;
      description = "Clear the terminal before rendering the motd.";
    };

    margin = t.mkSpacingOption {
      spacingDefaults = defaults.motd.margin;
      description = "Margin around the motd block: top/bottom blank lines, left/right offset columns. Sides supersede the x/y axes.";
    };

    align = lib.mkOption {
      type = t.alignType;
      default = defaults.motd.align;
      description = "Horizontal placement of the motd block against the terminal window (content inside stays left-aligned).";
    };

    verticalAlign = lib.mkOption {
      type = lib.types.enum [
        "top"
        "center"
        "bottom"
      ];
      default = defaults.motd.verticalAlign;
      description = "Vertical placement of the cleared MOTD body: top, center, or bottom (bottom preserves the prompt-adjacent default).";
    };

    padding = t.mkSpacingOption {
      spacingDefaults = defaults.motd.padding;
      description = "Inner padding between content and the block edge. The gradient divider, tagline, middle sections, and shortcuts are inset; title and status rows stay edge-to-edge. Sides supersede the x/y axes.";
    };

    header = lib.mkOption {
      default = {};
      description = "Filled hero bar: status chips plus tagline and subtitle activation copy beneath the title.";
      type = lib.types.submodule {
        options = {
          tagline = lib.mkOption {
            default = {};
            description = "Activation text rendered beneath the header rule.";
            type = lib.types.submodule {
              options = {
                text = lib.mkOption {
                  type = lib.types.str;
                  default = defaults.motd.header.tagline.text;
                  description = "Bold accent2 activation line (e.g. \"Dev Shell Activated\").";
                };
                subtitle = lib.mkOption {
                  type = lib.types.nullOr lib.types.str;
                  default = defaults.motd.header.tagline.subtitle or null;
                  description = "Faint muted supporting text (e.g. \"Your environment is ready\").";
                };
                layout = lib.mkOption {
                  type = lib.types.enum [
                    "stack"
                    "inline"
                  ];
                  default = defaults.motd.header.tagline.layout;
                  description = "How text + subtitle are arranged: stack (two lines) or inline (one row, joined by ·).";
                };
                align = lib.mkOption {
                  type = lib.types.enum [
                    "left"
                    "center"
                  ];
                  default = defaults.motd.header.tagline.align;
                  description = "Horizontal alignment of the tagline block within the content band.";
                };
              };
            };
          };
          background = lib.mkOption {
            type = t.bgType;
            default = defaults.motd.header.background;
            description = ''
              Header bar fill: true = raised lightened bar, null/false =
              transparent (fg-only, default), a color, or `{ relative = ±n; }`
              vs terminal bg.
            '';
            example = null;
          };
          statusHint = lib.mkOption {
            default = {};
            description = "Layout for the timestamp and reload hint derived from asynchronous status checks.";
            type = lib.types.submodule {
              options.layout = lib.mkOption {
                type = lib.types.enum [
                  "below"
                  "inline"
                ];
                default = defaults.motd.header.statusHint.layout;
                description = "Render the hint below the lights, or inline with lights left-aligned and the hint right-aligned.";
              };
              options.links = lib.mkOption {
                type = lib.types.listOf linkType;
                default = defaults.motd.header.statusHint.links;
                description = "Terminal hyperlinks appended after the reload hint (e.g. the repository).";
                example = [
                  {
                    label = "github";
                    url = "https://github.com/darkmatter/prelude";
                  }
                ];
              };
            };
          };
          status = lib.mkOption {
            type = lib.types.attrsOf t.headerStatusType;
            default = defaults.motd.header.status;
            description = ''
              Keyed status lights, sorted by `order` then name. Generated titles
              place them in a right-aligned row under the divider; wordmark
              layouts keep them in the header row.

              Static: `{ label?, status }` — always shows that text.
              Live: `{ label?, check, async?, ok?, fail?, failLevel? }`. By
              default, `async = true`: the cached result renders immediately,
              `check` refreshes it in the background, and a dim timestamp notes
              that reloading the shell will display the latest result. Set
              `async = false` only when the check should intentionally block
              rendering; synchronous checks show a spinner while running.

              Exit 0 paints a success dot with `ok` (or stdout); non-zero
              paints an error dot with `fail`. Set `failLevel = "warning"` for
              a non-fatal warning dot. Static status dots use the info color.
              Empty attrs hide the status region. Tight rows drop labels.
            '';
            example = {
              nix = {
                order = 100;
                label = "nix";
                check = "nix --version >/dev/null";
                async = false;
                ok = "ready";
              };
              flake = {
                order = 200;
                label = "flake";
                check = "test -f flake.nix";
                ok = "ok";
                fail = "missing";
              };
            };
          };
        };
      };
    };

    description = t.mkTextOption (
      defaults.motd.description
      // {
        text = descriptionText;
        description = "Styled text rendered beneath the header (theme fg role). Empty text hides it.";
      }
    );

    links = lib.mkOption {
      type = lib.types.listOf linkType;
      default = defaults.motd.links;
      description = "Terminal hyperlinks rendered beneath the description.";
      example = [
        {
          label = "github.com/darkmatter/prelude";
          url = "https://github.com/darkmatter/prelude";
        }
      ];
    };

    env = lib.mkOption {
      type = lib.types.listOf t.envItemType;
      default = defaults.motd.env;
      description = "Env info chips, rendered in order. Each item sets exactly one of `value` (static) or `probe` (command whose first output line becomes the value; skipped on failure).";
      example = [
        {
          label = "node";
          value = "22.3.0";
        }
        {
          label = "nix";
          probe = "nix --version | awk '{print $NF}'";
        }
      ];
    };

    recipes = lib.mkOption {
      type = lib.types.attrsOf t.recipeType;
      default = defaults.motd.recipes or {};
      description = "Optional project workflows keyed by name for setup, build, test, deploy, and similar work. Prefer `steps` ({ command } | { comment }); legacy `lines` are normalized into steps.";
      example.clean-local-stack = {
        title = "spin up a clean local stack";
        steps = [
          {comment = "start postgres + redis first";}
          {command = "just db:up";}
          {command = "just db:migrate && just db:seed";}
          {command = "just dev";}
        ];
      };
    };

    gettingStarted = lib.mkOption {
      default = {};
      description = "Labels for the unified commands + examples region.";
      type = lib.types.submodule {
        options = {
          heading = lib.mkOption {
            type = lib.types.str;
            default = defaults.motd.gettingStarted.heading or "";
            description = "Centered heading above the commands/examples groups.";
          };
          commandsLabel = lib.mkOption {
            type = lib.types.str;
            default = defaults.motd.gettingStarted.commandsLabel or "";
            description = "Dim sub-label above the commands list.";
          };
          examplesLabel = lib.mkOption {
            type = lib.types.str;
            default = defaults.motd.gettingStarted.examplesLabel or "";
            description = "Dim sub-label above the recipe codeblocks.";
          };
          commandNote = lib.mkOption {
            type = lib.types.str;
            default = defaults.motd.gettingStarted.commandNote or "";
            description = "Dim note under the commands list. Empty string hides it. Wrap commands in backticks for accent.";
          };
        };
      };
    };

    devShellHint = lib.mkOption {
      default = {};
      description = "Cached-devshell notice shown when the MOTD renders during a direnv load rather than interactive `nix develop`.";
      type = lib.types.submodule {
        options = {
          enable = lib.mkOption {
            type = lib.types.bool;
            default = defaults.motd.devShellHint.enable;
            description = "Show a cached-devshell notice pointing to `nix develop` during loader-only (`DIRENV_IN_ENVRC`) renders when workspace or prompt mode is enabled.";
          };
          style = lib.mkOption {
            type = lib.types.enum [
              "replace"
              "append"
            ];
            default = defaults.motd.devShellHint.style;
            description = ''
              How the cached-devshell notice is rendered:
              - `replace`: keep the header and shortcuts, omit commands and status lights, and render the bordered callout as the MOTD body.
              - `append`: render the full MOTD and append the bordered callout beneath the card.
            '';
          };
        };
      };
    };

    width = lib.mkOption {
      type = t.widthType;
      default = defaults.motd.width;
      description = "Content width, or \"full\" to fill the terminal width.";
    };

    maxWidth = lib.mkOption {
      type = lib.types.nullOr lib.types.ints.unsigned;
      default = defaults.motd.maxWidth;
      description = "Maximum content width.";
    };

    fullscreen = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Fill the entire terminal width with no cap. Equivalent to width = \"full\" and maxWidth = null.";
    };
  };
}
