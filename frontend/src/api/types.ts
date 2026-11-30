// Types mirror the Go DTOs in internal/web/dto.go and friends.

export type TransactionType = "Income" | "Expense";

export interface TransactionDTO {
  id: number;
  date: string; // RFC3339 from the server
  category: string;
  description: string;
  amount: number;
  type: TransactionType;
  // The recurring rule that added this transaction, if any.
  recurringId?: number | null;
}

export interface TransactionsResponse {
  transactions: TransactionDTO[];
  count: number;
}

export interface SearchTransactionsRequest {
  query?: string;
  category?: string;
  type?: TransactionType | "";
  dateFrom?: string; // YYYY-MM-DD
  dateTo?: string; // YYYY-MM-DD
  amountMin?: number;
  amountMax?: number;
  offset?: number;
  limit?: number;
}

export interface SearchTransactionsResponse {
  transactions: TransactionDTO[];
  total: number;
  offset: number;
  limit: number;
}

export interface CreateTransactionRequest {
  type: TransactionType;
  category: string;
  amount: number;
  description: string;
  date: string; // YYYY-MM-DD
  // Also create a monthly recurring rule from this transaction.
  repeatMonthly?: boolean;
}

export interface CreateTransactionResponse {
  message: string;
  recurring?: RecurringDTO;
}

export interface RecurringDTO {
  id: number;
  type: TransactionType;
  category: string;
  amount: number;
  currency: string;
  description: string;
  dayOfMonth: number;
  nextDueDate: string; // YYYY-MM-DD, UTC
}

export interface RecurringListResponse {
  recurring: RecurringDTO[];
  count: number;
  totalExpense: number;
  totalIncome: number;
}

export interface RecurringInput {
  type: TransactionType;
  category: string;
  amount: number;
  description: string;
  dayOfMonth: number;
}

export interface EditTransactionRequest {
  id: number;
  category?: string;
  amount?: number;
  description?: string;
  date?: string; // YYYY-MM-DD
}

export interface StatsResponse {
  balance: number;
  totalIncome: number;
  totalExpenses: number;
  totalTransactions: number;
}

export interface BudgetResponse {
  hasBudget: boolean;
  amount?: number;
  currency?: string;
  spent?: number;
  pct?: number;
  month?: string; // YYYY-MM
}

export interface CategoryEntry {
  category: string;
  amount: number;
  count: number;
  pct: number;
}

export interface CategoryBreakdown {
  Expense: CategoryEntry[] | null;
  Income: CategoryEntry[] | null;
}

export interface MonthlyAnalyticsResponse {
  month: string;
  totalIncome: number;
  totalExpenses: number;
  balance: number;
  byCategory: CategoryBreakdown;
}

export interface MonthPoint {
  month: string; // YYYY-MM
  income: number;
  expense: number;
  balance: number;
}

export interface TrendResponse {
  from: string;
  to: string;
  points: MonthPoint[];
}

export interface YearMonthEntry {
  month: number; // 1..12
  income: number;
  expense: number;
  balance: number;
}

export interface YearAnalyticsResponse {
  year: number;
  totalIncome: number;
  totalExpenses: number;
  balance: number;
  byMonth: YearMonthEntry[];
  byCategory: CategoryBreakdown;
}

export interface MeResponse {
  name: string;
  username: string;
  email?: string;
  initials: string;
  hasEmail: boolean;
  currency: string;
  googleConnected: boolean;
  // Quick entry (AI, DeepSeek) choice. "" means: ask before the first use.
  quickEntry: "accepted" | "declined" | "";
  quickEntryPolicyVersion: string;
}

export interface AuthMethods {
  google: boolean;
  passkey: boolean;
}

export interface ParseTransactionResponse {
  type: TransactionType;
  category: string;
  amount: number;
  description: string;
  date: string; // YYYY-MM-DD
  duplicates: TransactionDTO[];
}

export interface DuplicateCheckResponse {
  duplicates: TransactionDTO[];
}

export interface PasskeyInfo {
  id: string;
  name: string;
  createdAt: string;
  lastUsedAt: string | null;
  // Made on another address (the old one). It does not work here.
  otherDomain?: boolean;
}

export interface ApiKeyInfo {
  id: number;
  name: string;
  // The first characters of the key, to tell keys apart.
  prefix: string;
  createdAt: string;
  lastUsedAt: string | null;
  expiresAt: string | null;
}

// The reply to making a key: the only time the key itself is sent.
export interface ApiKeyCreated extends ApiKeyInfo {
  key: string;
}

export interface MessageResponse {
  message: string;
}

export interface CategoryYearEntry {
  category: string;
  total: number;
  count: number;
  byMonth: number[]; // 12 entries, January first
}

export interface YearCategoriesResponse {
  year: number;
  type: TransactionType;
  categories: CategoryYearEntry[];
}
