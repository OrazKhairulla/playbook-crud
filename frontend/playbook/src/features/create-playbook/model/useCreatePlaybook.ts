import { useState} from "react";
import { playbookAPI } from "../../../entities/playbook/api/playbook";
import type { CreatePlaybookDto } from "../../../entities/playbook/model/playbook";

export function useCreatePlaybook(onSuccess?: () => void)  {
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);

    async function createPlaybook(playbook: CreatePlaybookDto) {
        setLoading(true);
        setError(null);

        try {
            await playbookAPI.create(playbook)
            onSuccess?.();
        } catch (err) {
            setError((err as Error).message);
        } finally {
            setLoading(false);
        }

        
    }
    
    return { createPlaybook, loading, error };
}