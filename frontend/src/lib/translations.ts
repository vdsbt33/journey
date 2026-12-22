export type Locale = "en" | "pt-BR";

export const SUPPORTED_LOCALES: Array<{ id: Locale; label: string }> = [
  { id: "en", label: "English" },
  { id: "pt-BR", label: "Português (Brasil)" },
];

export function normalizeLocale(raw?: string): Locale {
  return raw === "pt-BR" ? "pt-BR" : "en";
}

export interface TranslationDict {
  common: {
    today: string;
    yesterday: string;
    wordSingular: string;
    wordPlural: string;
    daySingular: string;
    dayPlural: string;
    settings: string;
    searchLogsShortcut: string;
    toggleSidebar: string;
    previousDayShortcut: string;
    nextDayShortcut: string;
    saving: string;
    saved: string;
    typewriterOnTooltip: string;
    typewriterOffTooltip: string;
    focusEnterTooltip: string;
    focusExitTooltip: string;
    titlePlaceholder: string;
  };
  sidebar: {
    brand: string;
    recentLogs: string;
    filteredLogs: string;
    hideRecentLogs: string;
    showRecentLogs: string;
    emptyDefault: string;
    emptyFiltered: string;
    untitledEntry: string;
    streak: string;
    longestStreak: string;
  };
  calendar: {
    weekdays: [string, string, string, string, string, string, string];
    previousMonth: string;
    nextMonth: string;
    today: string;
    daySummaryTooltip: string;
  };
  moods: {
    mood: string;
    clearMood: string;
    labels: {
      happy: string;
      neutral: string;
      sad: string;
      miserable: string;
      inspired: string;
      anxious: string;
      tired: string;
      sick: string;
    };
  };
  tags: {
    addButton: string;
    placeholder: string;
    filterBy: string;
    removeTag: string;
  };
  editor: {
    placeholder: string;
    toolbarLabel: string;
    fontFamily: string;
    decreaseFontSize: string;
    fontSize: string;
    increaseFontSize: string;
    heading1: string;
    heading2: string;
    heading3: string;
    bold: string;
    italic: string;
    underline: string;
    strikethrough: string;
    inlineCode: string;
    inkColor: string;
    highlighter: string;
    alignLeft: string;
    alignCenter: string;
    alignRight: string;
    justify: string;
    bulletList: string;
    numberedList: string;
    checklist: string;
    quote: string;
    divider: string;
    link: string;
    linkPlaceholder: string;
    setLink: string;
    insertImage: string;
    attachFile: string;
    fontCategories: {
      Serif: string;
      Sans: string;
      Mono: string;
      Handwritten: string;
    };
    inkSwatches: {
      default: string;
      espresso: string;
      terracotta: string;
      forest: string;
      slateBlue: string;
      plum: string;
      ochre: string;
      crimson: string;
    };
    highlightSwatches: {
      none: string;
      butter: string;
      peach: string;
      sage: string;
      lavender: string;
      rose: string;
    };
    imageSizes: {
      small: string;
      medium: string;
      large: string;
      full: string;
    };
    imageCaptionPlaceholder: string;
    attachmentDefaultName: string;
    attachmentClickToOpen: string;
  };
  search: {
    ariaLabel: string;
    placeholder: string;
    searching: string;
    noMatches: string;
    wordCount: string;
  };
  settings: {
    title: string;
    tabs: {
      general: string;
      appearance: string;
      sound: string;
      data: string;
    };
    general: {
      language: string;
      languageDesc: string;
      spellcheck: string;
      spellcheckDesc: string;
      showRecentLogs: string;
      showRecentLogsDesc: string;
    };
    appearance: {
      theme: string;
      themes: {
        light: { label: string; desc: string };
        sepia: { label: string; desc: string };
        dark: { label: string; desc: string };
      };
      defaultFont: string;
      defaultSize: string;
      lineSpacing: string;
    };
    sound: {
      enable: string;
      enableDesc: string;
      profile: string;
      profiles: {
        vintage: { label: string; desc: string };
        mechanical: { label: string; desc: string };
        soft: { label: string; desc: string };
      };
      volume: string;
      testButton: string;
    };
    data: {
      storageLocation: string;
      exportBackupTitle: string;
      exportBackupDesc: string;
      importBackupTitle: string;
      importBackupDesc: string;
      savedTo: string;
      exportFailed: string;
      importConfirmTitle: string;
      importConfirmBody: string;
      importConfirmButton: string;
      importCancelButton: string;
      importing: string;
      importedSummary: string;
      importFailed: string;
    };
  };
  contextMenu: {
    loadingSuggestions: string;
    noSuggestions: string;
    addToDictionary: string;
    ignore: string;
    cut: string;
    copy: string;
    paste: string;
    selectAll: string;
  };
}

export const TRANSLATIONS: Record<Locale, TranslationDict> = {
  en: {
    common: {
      today: "Today",
      yesterday: "Yesterday",
      wordSingular: "word",
      wordPlural: "words",
      daySingular: "day",
      dayPlural: "days",
      settings: "Settings",
      searchLogsShortcut: "Search logs (Ctrl+K)",
      toggleSidebar: "Toggle sidebar",
      previousDayShortcut: "Previous day (Alt+←)",
      nextDayShortcut: "Next day (Alt+→)",
      saving: "Saving…",
      saved: "Saved",
      typewriterOnTooltip: "Typewriter sound on (click to mute)",
      typewriterOffTooltip: "Typewriter sound off (click to enable)",
      focusEnterTooltip: "Focus mode (Ctrl+\\)",
      focusExitTooltip: "Exit focus mode (Ctrl+\\)",
      titlePlaceholder: "Give this day a title…",
    },
    sidebar: {
      brand: "Journey",
      recentLogs: "Recent Logs",
      filteredLogs: "Filtered Logs",
      hideRecentLogs: "Hide recent logs",
      showRecentLogs: "Show recent logs",
      emptyDefault: "Your journal starts today. Write your first page.",
      emptyFiltered: "No entries match this filter.",
      untitledEntry: "Untitled entry",
      streak: "{count} streak",
      longestStreak: "Longest streak: {count} days",
    },
    calendar: {
      weekdays: ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"],
      previousMonth: "Previous month",
      nextMonth: "Next month",
      today: "Today",
      daySummaryTooltip: "{title} · {count} {unit}",
    },
    moods: {
      mood: "Mood",
      clearMood: "Clear mood",
      labels: {
        happy: "Happy",
        neutral: "Neutral",
        sad: "Sad",
        miserable: "Miserable",
        inspired: "Inspired",
        anxious: "Anxious",
        tired: "Tired",
        sick: "Sick",
      },
    },
    tags: {
      addButton: "tag",
      placeholder: "add tag…",
      filterBy: "Filter by #{tag}",
      removeTag: "Remove tag",
    },
    editor: {
      placeholder: "Begin writing your thoughts for today…",
      toolbarLabel: "Formatting toolbar",
      fontFamily: "Font family",
      decreaseFontSize: "Decrease font size",
      fontSize: "Font size",
      increaseFontSize: "Increase font size",
      heading1: "Heading 1",
      heading2: "Heading 2",
      heading3: "Heading 3",
      bold: "Bold (Ctrl+B)",
      italic: "Italic (Ctrl+I)",
      underline: "Underline (Ctrl+U)",
      strikethrough: "Strikethrough",
      inlineCode: "Inline code",
      inkColor: "Ink color",
      highlighter: "Highlighter",
      alignLeft: "Align left",
      alignCenter: "Align center",
      alignRight: "Align right",
      justify: "Justify",
      bulletList: "Bullet list",
      numberedList: "Numbered list",
      checklist: "Checklist",
      quote: "Quote",
      divider: "Divider",
      link: "Link",
      linkPlaceholder: "https://example.com",
      setLink: "Set",
      insertImage: "Insert image",
      attachFile: "Attach file",
      fontCategories: {
        Serif: "Serif",
        Sans: "Sans",
        Mono: "Mono",
        Handwritten: "Handwritten",
      },
      inkSwatches: {
        default: "Default Ink",
        espresso: "Espresso",
        terracotta: "Terracotta",
        forest: "Forest",
        slateBlue: "Slate Blue",
        plum: "Plum",
        ochre: "Ochre",
        crimson: "Crimson",
      },
      highlightSwatches: {
        none: "None",
        butter: "Butter",
        peach: "Peach",
        sage: "Sage",
        lavender: "Lavender",
        rose: "Rose",
      },
      imageSizes: {
        small: "Small",
        medium: "Medium",
        large: "Large",
        full: "Full",
      },
      imageCaptionPlaceholder: "Add a caption…",
      attachmentDefaultName: "Attachment",
      attachmentClickToOpen: "Click to open",
    },
    search: {
      ariaLabel: "Search journal",
      placeholder: "Search all your pages…",
      searching: "Searching…",
      noMatches: "No matching entries found.",
      wordCount: "{count} {unit}",
    },
    settings: {
      title: "Settings",
      tabs: {
        general: "General",
        appearance: "Appearance",
        sound: "Typewriter Sound",
        data: "Export & Data",
      },
      general: {
        language: "Language",
        languageDesc: "Choose the interface and spellcheck language",
        spellcheck: "Spellcheck",
        spellcheckDesc: "Underline misspelled words while writing",
        showRecentLogs: "Show Recent Logs",
        showRecentLogsDesc: "Display the list of recent entries in the sidebar",
      },
      appearance: {
        theme: "Theme",
        themes: {
          light: { label: "Warm Paper", desc: "Cream parchment & espresso ink" },
          sepia: { label: "Sepia Linen", desc: "Aged notebook & warm sienna" },
          dark: { label: "Charcoal", desc: "Candlelight dark mode" },
        },
        defaultFont: "Default Font",
        defaultSize: "Default Size",
        lineSpacing: "Line Spacing",
      },
      sound: {
        enable: "Enable Typewriter Sound",
        enableDesc: "Play tactile acoustic keystrokes as you write",
        profile: "Sound Profile",
        profiles: {
          vintage: { label: "Vintage", desc: "Classic metal key strike & warm thud" },
          mechanical: { label: "Mechanical", desc: "Crisp tactile click" },
          soft: { label: "Soft Felt", desc: "Gentle muted acoustic tap" },
        },
        volume: "Volume",
        testButton: "Test Typewriter Sound",
      },
      data: {
        storageLocation: "Local Storage Location",
        exportBackupTitle: "Export Full Backup (.zip)",
        exportBackupDesc: "Save all entries, tags, settings, and attachments in one archive",
        importBackupTitle: "Import Backup (.zip)",
        importBackupDesc:
          "Restore all entries, settings, and attachments from a backup archive",
        savedTo: "Saved to {path}",
        exportFailed: "Export failed: {error}",
        importConfirmTitle: "Replace all local data?",
        importConfirmBody:
          "Importing {filename} ({entries} entries, {attachments} attachments) will permanently replace all current entries, settings, and attachments.",
        importConfirmButton: "Replace Everything",
        importCancelButton: "Cancel",
        importing: "Restoring backup…",
        importedSummary: "Restored {entries} entries and {attachments} attachments.",
        importFailed: "Import failed: {error}",
      },
    },
    contextMenu: {
      loadingSuggestions: "Checking…",
      noSuggestions: "No suggestions",
      addToDictionary: "Add to dictionary",
      ignore: "Ignore",
      cut: "Cut",
      copy: "Copy",
      paste: "Paste",
      selectAll: "Select All",
    },
  },
  "pt-BR": {
    common: {
      today: "Hoje",
      yesterday: "Ontem",
      wordSingular: "palavra",
      wordPlural: "palavras",
      daySingular: "dia",
      dayPlural: "dias",
      settings: "Configurações",
      searchLogsShortcut: "Buscar registros (Ctrl+K)",
      toggleSidebar: "Alternar barra lateral",
      previousDayShortcut: "Dia anterior (Alt+←)",
      nextDayShortcut: "Próximo dia (Alt+→)",
      saving: "Salvando…",
      saved: "Salvo",
      typewriterOnTooltip: "Som de máquina ativado (clique para silenciar)",
      typewriterOffTooltip: "Som de máquina desativado (clique para ativar)",
      focusEnterTooltip: "Modo foco (Ctrl+\\)",
      focusExitTooltip: "Sair do modo foco (Ctrl+\\)",
      titlePlaceholder: "Dê um título a este dia…",
    },
    sidebar: {
      brand: "Journey",
      recentLogs: "Registros Recentes",
      filteredLogs: "Registros Filtrados",
      hideRecentLogs: "Ocultar registros recentes",
      showRecentLogs: "Exibir registros recentes",
      emptyDefault: "Seu diário começa hoje. Escreva sua primeira página.",
      emptyFiltered: "Nenhum registro corresponde a este filtro.",
      untitledEntry: "Registro sem título",
      streak: "{count} de sequência",
      longestStreak: "Maior sequência: {count} dias",
    },
    calendar: {
      weekdays: ["Do", "Se", "Te", "Qu", "Qu", "Se", "Sá"],
      previousMonth: "Mês anterior",
      nextMonth: "Próximo mês",
      today: "Hoje",
      daySummaryTooltip: "{title} · {count} {unit}",
    },
    moods: {
      mood: "Humor",
      clearMood: "Limpar humor",
      labels: {
        happy: "Feliz",
        neutral: "Neutro",
        sad: "Triste",
        miserable: "Miserável",
        inspired: "Inspirado",
        anxious: "Ansioso",
        tired: "Cansado",
        sick: "Doente",
      },
    },
    tags: {
      addButton: "tag",
      placeholder: "adicionar tag…",
      filterBy: "Filtrar por #{tag}",
      removeTag: "Remover tag",
    },
    editor: {
      placeholder: "Comece a escrever seus pensamentos de hoje…",
      toolbarLabel: "Barra de formatação",
      fontFamily: "Família da fonte",
      decreaseFontSize: "Diminuir tamanho da fonte",
      fontSize: "Tamanho da fonte",
      increaseFontSize: "Aumentar tamanho da fonte",
      heading1: "Título 1",
      heading2: "Título 2",
      heading3: "Título 3",
      bold: "Negrito (Ctrl+B)",
      italic: "Itálico (Ctrl+I)",
      underline: "Sublinhado (Ctrl+U)",
      strikethrough: "Tachado",
      inlineCode: "Código em linha",
      inkColor: "Cor da tinta",
      highlighter: "Marca-texto",
      alignLeft: "Alinhar à esquerda",
      alignCenter: "Centralizar",
      alignRight: "Alinhar à direita",
      justify: "Justificar",
      bulletList: "Lista com marcadores",
      numberedList: "Lista numerada",
      checklist: "Lista de tarefas",
      quote: "Citação",
      divider: "Divisor",
      link: "Link",
      linkPlaceholder: "https://exemplo.com",
      setLink: "Aplicar",
      insertImage: "Inserir imagem",
      attachFile: "Anexar arquivo",
      fontCategories: {
        Serif: "Serifa",
        Sans: "Sem serifa",
        Mono: "Mono",
        Handwritten: "Manuscrita",
      },
      inkSwatches: {
        default: "Tinta padrão",
        espresso: "Expresso",
        terracotta: "Terracota",
        forest: "Floresta",
        slateBlue: "Azul ardósia",
        plum: "Ameixa",
        ochre: "Ocre",
        crimson: "Carmesim",
      },
      highlightSwatches: {
        none: "Nenhum",
        butter: "Manteiga",
        peach: "Pêssego",
        sage: "Sálvia",
        lavender: "Lavanda",
        rose: "Rosa",
      },
      imageSizes: {
        small: "Pequena",
        medium: "Média",
        large: "Grande",
        full: "Completa",
      },
      imageCaptionPlaceholder: "Adicionar legenda…",
      attachmentDefaultName: "Anexo",
      attachmentClickToOpen: "Clique para abrir",
    },
    search: {
      ariaLabel: "Buscar no diário",
      placeholder: "Busque em todas as suas páginas…",
      searching: "Buscando…",
      noMatches: "Nenhum registro encontrado.",
      wordCount: "{count} {unit}",
    },
    settings: {
      title: "Configurações",
      tabs: {
        general: "Geral",
        appearance: "Aparência",
        sound: "Som de Máquina",
        data: "Exportar e Dados",
      },
      general: {
        language: "Idioma",
        languageDesc: "Escolha o idioma da interface e da verificação ortográfica",
        spellcheck: "Verificação ortográfica",
        spellcheckDesc: "Sublinhar palavras com erro enquanto escreve",
        showRecentLogs: "Exibir registros recentes",
        showRecentLogsDesc: "Mostrar a lista de registros recentes na barra lateral",
      },
      appearance: {
        theme: "Tema",
        themes: {
          light: { label: "Papel Quente", desc: "Pergaminho creme e tinta expresso" },
          sepia: { label: "Linho Sépia", desc: "Caderno envelhecido e siena suave" },
          dark: { label: "Carvão", desc: "Modo escuro à luz de velas" },
        },
        defaultFont: "Fonte padrão",
        defaultSize: "Tamanho padrão",
        lineSpacing: "Espaçamento entre linhas",
      },
      sound: {
        enable: "Ativar som de máquina de escrever",
        enableDesc: "Reproduzir teclas acústicas táteis enquanto escreve",
        profile: "Perfil sonoro",
        profiles: {
          vintage: { label: "Vintage", desc: "Batida metálica clássica e grave suave" },
          mechanical: { label: "Mecânico", desc: "Clique tátil nítido" },
          soft: { label: "Feltro Suave", desc: "Toque acústico leve e discreto" },
        },
        volume: "Volume",
        testButton: "Testar som de máquina",
      },
      data: {
        storageLocation: "Local de armazenamento",
        exportBackupTitle: "Exportar backup completo (.zip)",
        exportBackupDesc:
          "Salvar todos os registros, tags, configurações e anexos em um único arquivo",
        importBackupTitle: "Importar backup (.zip)",
        importBackupDesc:
          "Restaurar todos os registros, configurações e anexos de um arquivo de backup",
        savedTo: "Salvo em {path}",
        exportFailed: "Falha ao exportar: {error}",
        importConfirmTitle: "Substituir todos os dados locais?",
        importConfirmBody:
          "Importar {filename} ({entries} registros, {attachments} anexos) substituirá permanentemente todos os registros, configurações e anexos atuais.",
        importConfirmButton: "Substituir tudo",
        importCancelButton: "Cancelar",
        importing: "Restaurando backup…",
        importedSummary: "Restaurados {entries} registros e {attachments} anexos.",
        importFailed: "Falha ao importar: {error}",
      },
    },
    contextMenu: {
      loadingSuggestions: "Verificando…",
      noSuggestions: "Sem sugestões",
      addToDictionary: "Adicionar ao dicionário",
      ignore: "Ignorar",
      cut: "Recortar",
      copy: "Copiar",
      paste: "Colar",
      selectAll: "Selecionar tudo",
    },
  },
};
