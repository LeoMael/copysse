import { useAllAccounts, useChecks, useSetupPlan } from "../../hooks/queries";
import { lastUsedServer, useServerChecks, useServers } from "../../hooks/serverQueries";
import { attention, type Attention } from "./homeSummary";

/** Lo que pide atención; `loading` mientras no se sabe cómo está este equipo (el servidor puede llegar después). */
export function useAttention(): { items: Attention[]; loading: boolean } {
  const setup = useSetupPlan();
  const accounts = useAllAccounts();
  const checks = useChecks();
  const server = lastUsedServer(useServers().data);
  const health = useServerChecks(server?.name);
  return {
    items: attention({ setup: setup.data, accounts: accounts.data, checks: checks.data, server: { server, checks: health.data, error: health.error } }),
    loading: setup.loading || accounts.loading || checks.loading,
  };
}
