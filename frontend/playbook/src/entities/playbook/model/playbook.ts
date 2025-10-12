export interface Playbook {
    id: string;
    name: string;
    description: string;
    category: string;
    version: string;
    status: string;
    tags: string[];
    created_at: string;
    updated_at: string;
    deleted: boolean;
}

export interface CreatePlaybookDto {
    id: string;
    name: string;
    description: string;
    category: string;
    version: string;
    status: string;
    tags: string[];
}
