import { PlaybookCard } from "../../features/playbook/ui/PlaybookCard";
import { Container, Table } from "react-bootstrap";

export function PlaybooksList() {
    const playbook =  [
        {
            id: 1,
            name: "Playbook 1",
            description: "Description 1",
            category: "Category 1",
            version: "1.0",
            status: "Active",
            tags: ["tag1", "tag2"],
            created_at: "2023-10-01",
            updated_at: "2023-10-02",
        },
        {
            id: 1,
            name: "Playbook 1",
            description: "Description 1",
            category: "Category 1",
            version: "1.0",
            status: "Active",
            tags: ["tag1", "tag2"],
            created_at: "2023-10-01",
            updated_at: "2023-10-02",
        },        {
            id: 1,
            name: "Playbook 1",
            description: "Description 1",
            category: "Category 1",
            version: "1.0",
            status: "Active",
            tags: ["tag1", "tag2"],
            created_at: "2023-10-01",
            updated_at: "2023-10-02",
        },
        {
            id: 1,
            name: "Playbook 1",
            description: "Description 1",
            category: "Category 1",
            version: "1.0",
            status: "Active",
            tags: ["tag1", "tag2"],
            created_at: "2023-10-01",
            updated_at: "2023-10-02",
        },        {
            id: 1,
            name: "Playbook 1",
            description: "Description 1",
            category: "Category 1",
            version: "1.0",
            status: "Active",
            tags: ["tag1", "tag2"],
            created_at: "2023-10-01",
            updated_at: "2023-10-02",
        },
        {
            id: 1,
            name: "Playbook 1",
            description: "Description 1",
            category: "Category 1",
            version: "1.0",
            status: "Active",
            tags: ["tag1", "tag2"],
            created_at: "2023-10-01",
            updated_at: "2023-10-02",
        }
    ];

    return (
        <Container>
            <Table striped bordered hover responsive >
            <thead>
                <tr>
                <th>Name</th>
                <th>Created_at</th>
                <th>Updated_at</th>
                <th>Description</th>
                <th>Category</th>
                <th>Version</th>
                <th>Status</th>
                </tr>
            </thead>
            <tbody>
                {playbook?.map((playbook) => ( 
                    <PlaybookCard key={playbook.id} playbook={playbook} />
                ))}
            </tbody>
            </Table>
        </Container>
  );
}