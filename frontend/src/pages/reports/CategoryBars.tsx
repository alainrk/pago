import styles from "./CategoryBars.module.css";
import { ProgressBar } from "../../components/ProgressBar";
import { Icon } from "../../components/Icon";
import { useIsMobile } from "../../lib/useMediaQuery";
import { formatMoney } from "../../lib/format";
import { usePrivacy } from "../../lib/privacy";

export interface CategoryRow {
  key: string;
  label: string;
  amount: number;
  pct: number;
}

// CategoryBars renders the "Spending by category" rows: label, progress bar,
// amount and percentage. Only the top category gets the teal bar; the rest
// stay muted so the colour points at one thing. The amount column is hidden
// on mobile. With onSelect, every row becomes a button with a trailing
// chevron.
export function CategoryBars({ rows, currency, onSelect }: { rows: CategoryRow[]; currency: string; onSelect?: (key: string) => void }) {
  const mobile = useIsMobile();
  const { hidden } = usePrivacy();
  const max = Math.max(1, ...rows.map((r) => r.amount));
  return (
    <div className={styles.rows}>
      {rows.map((r, i) => {
        const rowCls = onSelect ? `${styles.row} ${styles.withChevron} ${styles.tappable}` : styles.row;
        const content = (
          <>
            <div className={styles.label}>{r.label}</div>
            <ProgressBar pct={(r.amount / max) * 100} tone={i === 0 ? "brand" : "faint"} height={mobile ? 7 : 8} label={`${r.label} ${r.pct}%`} />
            <div className={`mono ${styles.amount}`}>{formatMoney(r.amount, currency, { hidden })}</div>
            <div className={`mono ${styles.pct}`}>{r.pct}%</div>
            {onSelect && (
              <div className={styles.chevron}>
                <Icon name="arrow-right" size={14} />
              </div>
            )}
          </>
        );
        return onSelect ? (
          <button key={r.key} type="button" className={rowCls} onClick={() => onSelect(r.key)} aria-label={`${r.label}: open breakdown`}>
            {content}
          </button>
        ) : (
          <div key={r.key} className={rowCls}>
            {content}
          </div>
        );
      })}
    </div>
  );
}
