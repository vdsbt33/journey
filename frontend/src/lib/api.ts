import * as JournalService from "../../bindings/journey/internal/service/journalservice";
import type {
  DaySummary,
  Entry,
  JournalStats,
  SaveEntryRequest,
  SearchResult,
  Settings,
  TagCount,
} from "../../bindings/journey/internal/db/models";
import type { SavedAttachment } from "../../bindings/journey/internal/attachments/models";
import type {
  BackupPreview,
  ImportResult,
} from "../../bindings/journey/internal/service/models";

export type {
  DaySummary,
  Entry,
  JournalStats,
  SaveEntryRequest,
  SearchResult,
  Settings,
  TagCount,
  SavedAttachment,
  BackupPreview,
  ImportResult,
};

export const DEFAULT_SETTINGS: Settings = {
  theme: "light",
  defaultFont: "Newsreader",
  defaultFontSize: 18,
  lineHeight: 1.75,
  typewriterEnabled: true,
  typewriterProfile: "vintage",
  typewriterVolume: 0.55,
  sidebarOpen: true,
  spellcheck: true,
  language: "en",
  showRecentLogs: true,
  customDictionary: [],
};

export const api = {
  async getDataDir(): Promise<string> {
    return JournalService.GetDataDir();
  },
  async getEntry(date: string): Promise<Entry> {
    const res = await JournalService.GetEntry(date);
    return (
      res ?? {
        date,
        title: "",
        contentJson: "{}",
        contentHtml: "",
        plainText: "",
        mood: "",
        tags: [],
        wordCount: 0,
        createdAt: "",
        updatedAt: "",
        exists: false,
      }
    );
  },
  async saveEntry(req: SaveEntryRequest): Promise<Entry> {
    const res = await JournalService.SaveEntry(req);
    return (
      res ?? {
        date: req.date,
        title: req.title,
        contentJson: req.contentJson,
        contentHtml: req.contentHtml,
        plainText: req.plainText,
        mood: req.mood,
        tags: req.tags,
        wordCount: req.wordCount,
        createdAt: "",
        updatedAt: "",
        exists: false,
      }
    );
  },
  async deleteEntry(date: string): Promise<void> {
    return JournalService.DeleteEntry(date);
  },
  async getMonthSummary(year: number, month: number): Promise<DaySummary[]> {
    return (await JournalService.GetMonthSummary(year, month)) ?? [];
  },
  async listEntries(
    mood = "",
    tag = "",
    limit = 60,
    offset = 0
  ): Promise<DaySummary[]> {
    return (await JournalService.ListEntries(mood, tag, limit, offset)) ?? [];
  },
  async searchEntries(
    query: string,
    tag = "",
    mood = ""
  ): Promise<SearchResult[]> {
    return (await JournalService.SearchEntries(query, tag, mood)) ?? [];
  },
  async listTags(): Promise<TagCount[]> {
    return (await JournalService.ListTags()) ?? [];
  },
  async getStats(today: string): Promise<JournalStats> {
    return (
      (await JournalService.GetStats(today)) ?? {
        totalEntries: 0,
        totalWords: 0,
        currentStreak: 0,
        longestStreak: 0,
      }
    );
  },
  async getSettings(): Promise<Settings> {
    const s = await JournalService.GetSettings();
    return s
      ? {
          ...DEFAULT_SETTINGS,
          ...s,
          customDictionary: s.customDictionary ?? [],
        }
      : { ...DEFAULT_SETTINGS };
  },
  async saveSettings(settings: Settings): Promise<Settings> {
    const s = await JournalService.SaveSettings(settings);
    return s
      ? {
          ...DEFAULT_SETTINGS,
          ...s,
          customDictionary: s.customDictionary ?? [],
        }
      : { ...settings, customDictionary: settings.customDictionary ?? [] };
  },
  async uploadAttachmentBase64(
    origName: string,
    mimeType: string,
    base64Data: string
  ): Promise<SavedAttachment | null> {
    return JournalService.UploadAttachmentBase64(origName, mimeType, base64Data);
  },
  async pickAttachment(imagesOnly: boolean): Promise<SavedAttachment | null> {
    return JournalService.PickAttachment(imagesOnly);
  },
  async openAttachment(filename: string): Promise<void> {
    return JournalService.OpenAttachment(filename);
  },
  async exportBackup(): Promise<string> {
    return JournalService.ExportBackup();
  },
  async pickBackupFile(): Promise<BackupPreview | null> {
    return JournalService.PickBackupFile();
  },
  async importBackupFromPath(srcPath: string): Promise<ImportResult | null> {
    return JournalService.ImportBackupFromPath(srcPath);
  },
  async hasNativeAudio(): Promise<boolean> {
    try {
      return await JournalService.HasNativeAudio();
    } catch {
      return false;
    }
  },
  async playTypewriterKey(
    kind: string,
    profile: string,
    volume: number
  ): Promise<void> {
    return JournalService.PlayTypewriterKey(kind, profile, volume);
  },
};
