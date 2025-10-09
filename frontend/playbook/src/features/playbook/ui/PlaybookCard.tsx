import  type { Playbook }from "../model/playbook";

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

