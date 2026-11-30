import { useState } from "react";
import { Card, CardTitle, CardSubtitle } from "../components/Card";
import { Button } from "../components/Button";
import { Icon } from "../components/Icon";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { PageLoading, ErrorNote } from "../components/Spinner";
import { useToast } from "../components/Toast";
import { useSessionGuard } from "../auth/AuthContext";
import { useQuery } from "../lib/useQuery";
import { useIsMobile } from "../lib/useMediaQuery";
import { account } from "../api/endpoints";
import { API_BASE_URL } from "../api/client";
import type { ApiKeyCreated, ApiKeyInfo } from "../api/types";
import { agentNote, apiLinks } from "../lib/apiLinks";
import { formatDateFull, formatRelativeDay } from "../lib/format";
import styles from "./SettingsPage.module.css";

function keyMeta(key: ApiKeyInfo): string {
  const parts = [`${key.prefix}…`, `Added ${formatDateFull(key.createdAt)}`, `Last used ${key.lastUsedAt ? formatRelativeDay(key.lastUsedAt) : "never"}`];
  if (key.expiresAt) {
    parts.push(new Date(key.expiresAt) < new Date() ? "Expired" : `Expires ${formatDateFull(key.expiresAt)}`);
  }
  return parts.join(" · ");
}

// ApiKeysCard is the Settings card for API keys. It also shows the API
// endpoint and the docs link, so all an agent needs is in one place.
export function ApiKeysCard() {
  const { toast } = useToast();
  const guard = useSessionGuard();
  const isMobile = useIsMobile();
  const links = apiLinks(API_BASE_URL, window.location.origin);

  const { data, loading, error, reload } = useQuery(() => account.apiKeys(), []);
  const keys = data?.keys ?? [];
  const max = data?.max ?? 3;

  const [showForm, setShowForm] = useState(false);
  const [name, setName] = useState("");
  const [creating, setCreating] = useState(false);
  const [created, setCreated] = useState<ApiKeyCreated | null>(null);
  const [revokeKey, setRevokeKey] = useState<ApiKeyInfo | null>(null);
  const [revoking, setRevoking] = useState(false);

  async function copy(text: string, done: string) {
    try {
      await navigator.clipboard.writeText(text);
      toast(done);
    } catch {
      toast("Could not copy. Select the text and copy it by hand.", "error");
    }
  }

  async function handleCreate() {
    const trimmed = name.trim();
    if (!trimmed) {
      toast("Give the key a name", "error");
      return;
    }
    setCreating(true);
    try {
      setCreated(await account.apiKeyCreate(trimmed));
      setShowForm(false);
      setName("");
      reload();
    } catch (err) {
      if (guard(err)) return;
      toast(err instanceof Error ? err.message : "Could not create the API key", "error");
    } finally {
      setCreating(false);
    }
  }

  async function confirmRevoke() {
    if (!revokeKey) return;
    setRevoking(true);
    try {
      await account.apiKeyRevoke(revokeKey.id);
      if (created?.id === revokeKey.id) setCreated(null);
      setRevokeKey(null);
      reload();
      toast("API key revoked");
    } catch (err) {
      if (guard(err)) return;
      toast(err instanceof Error ? err.message : "Could not revoke the API key", "error");
    } finally {
      setRevoking(false);
    }
  }

  const linkRow = (label: string, value: string) => (
    <div className={styles.linkRow}>
      <div className={styles.linkRowText}>
        <span className={styles.linkRowLabel}>{label}</span>
        <span className={`mono ${styles.linkRowValue}`}>{value}</span>
      </div>
      <button type="button" className={styles.pkDelete} aria-label={`Copy the ${label}`} onClick={() => void copy(value, `${label} copied`)}>
        <Icon name="copy" size={15} />
      </button>
    </div>
  );

  const listBlock =
    loading && !data ? (
      <PageLoading />
    ) : error ? (
      <ErrorNote message={error} onRetry={reload} />
    ) : keys.length === 0 ? (
      <div className={styles.note}>No API keys yet.</div>
    ) : (
      <div className={styles.pkList}>
        {keys.map((key) => (
          <div key={key.id} className={styles.pkRow}>
            <Icon name="shield-lock" size={19} style={{ color: "var(--brand-dark)" }} />
            <div className={styles.pkInfo}>
              <div className={styles.pkName}>{key.name}</div>
              <div className={styles.pkMeta}>{keyMeta(key)}</div>
            </div>
            <button type="button" className={styles.pkDelete} aria-label={`Revoke API key ${key.name}`} onClick={() => setRevokeKey(key)}>
              <Icon name="trash" size={15} />
            </button>
          </div>
        ))}
      </div>
    );

  const createdBlock = created && (
    <div className={styles.newKey}>
      <div className={styles.newKeyTitle}>New key: {created.name}</div>
      <label className="visually-hidden" htmlFor="new-api-key">
        Your new API key
      </label>
      <input id="new-api-key" className="input is-mono" readOnly value={created.key} onFocus={(e) => e.target.select()} />
      <div className={styles.note}>Copy it now and keep it somewhere safe. You will not see it again.</div>
      <div className={styles.newKeyActions}>
        <Button variant="secondary" size="sm" onClick={() => setCreated(null)}>
          Done
        </Button>
        <Button variant="primary" size="sm" icon="copy" onClick={() => void copy(created.key, "API key copied")}>
          Copy key
        </Button>
      </div>
    </div>
  );

  const createBlock = showForm ? (
    <form
      className={styles.pkForm}
      onSubmit={(e) => {
        e.preventDefault();
        void handleCreate();
      }}
    >
      <label className="visually-hidden" htmlFor="api-key-name">
        API key name
      </label>
      <input
        id="api-key-name"
        className="input"
        placeholder="Name, for example My coding agent"
        maxLength={100}
        value={name}
        onChange={(e) => setName(e.target.value)}
        disabled={creating}
        autoFocus
      />
      <div className={styles.pkFormActions}>
        <Button variant="secondary" size="sm" onClick={() => setShowForm(false)} disabled={creating}>
          Cancel
        </Button>
        <Button variant="primary" size="sm" type="submit" loading={creating}>
          Create
        </Button>
      </div>
    </form>
  ) : (
    <Button variant="primary" icon="plus" onClick={() => setShowForm(true)} disabled={!data || keys.length >= max} style={{ alignSelf: "flex-start" }}>
      Create an API key
    </Button>
  );

  return (
    <>
      <Card radius={isMobile ? "lg" : "md"} gap="16px">
        <div className={styles.pkHead}>
          <CardTitle>API keys</CardTitle>
          <CardSubtitle>Let a script or a coding agent use your Pago data. Give it the two links below and a key.</CardSubtitle>
        </div>
        <div className={styles.linkRows}>
          {linkRow("API endpoint", links.endpoint)}
          {linkRow("API docs", links.docs)}
          <Button variant="outline" size="sm" icon="copy" onClick={() => void copy(agentNote(links), "Links copied")} style={{ alignSelf: "flex-start" }}>
            Copy both for your agent
          </Button>
        </div>
        {createdBlock}
        {listBlock}
        {createBlock}
        <div className={styles.note}>
          Up to {max} keys. A key can read and change your transactions, budget and recurring items, but cannot manage keys or passkeys. All your keys share a limit of 400
          requests per minute.
        </div>
      </Card>
      <ConfirmDialog
        open={revokeKey !== null}
        title="Revoke API key"
        message={`Anything using "${revokeKey?.name ?? ""}" will stop working right away.`}
        confirmLabel="Revoke"
        danger
        busy={revoking}
        onConfirm={confirmRevoke}
        onCancel={() => setRevokeKey(null)}
      />
    </>
  );
}
