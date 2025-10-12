import type { Playbook } from "../../../entities/playbook/model/playbook";
import { Container, Table } from "react-bootstrap";
import { usePlaybooks } from "../model/usePlaybook";

export function PlaybooksList() {
    const {playbooks, loading} = usePlaybooks();

    if (loading) { 
        return <div>Loading...</div>;
    }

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
                {playbooks?.map((playbook) => ( 
                    <PlaybookCard key={playbook.id} playbook={playbook} />
                ))}
            </tbody>
            </Table>
        </Container>
  );
}

export const PlaybookCard: React.FC<{ playbook: Playbook }> = ({ playbook }) => {
    return (
        <tr>
            <td>{playbook.name}</td>
            <td>{playbook.created_at}</td>
            <td>{playbook.updated_at}</td>
            <td>{playbook.description}</td>
            <td>{playbook.category}</td>
            <td>{playbook.version}</td>
            <td>{playbook.status}</td>
        </tr>
    );   
}

