import { useEffect, useState } from "react";
import { playbookAPI } from "../../../entities/playbook/api/playbook";
import type { Playbook } from "../../../entities/playbook/model/playbook";

export function usePlaybooks() {
  const [playbooks, setPlaybooks] = useState<Playbook[]>([]);
  const [loading, setLoading] = useState(true);

  async function reload() {
    setLoading(true);
    const data = await playbookAPI.getAll();
    setPlaybooks(data);
    setLoading(false);
  }

  useEffect(() => {
    reload();
  }, []);

  return { playbooks, reload,loading};
}
