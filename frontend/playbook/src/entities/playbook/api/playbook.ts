import { apiRequest } from "../../../shared/api/base";
import type { Playbook ,CreatePlaybookDto} from "../model/playbook";


export const playbookAPI = {
    async getAll(): Promise<Playbook[]> {
        return apiRequest<Playbook[]>("/playbooks")
    },

    async create(data: CreatePlaybookDto): Promise<Playbook> {
        return apiRequest<Playbook>("/playbooks", {
            method: "POST",
            body: JSON.stringify(data),
        });
    },
        
};


