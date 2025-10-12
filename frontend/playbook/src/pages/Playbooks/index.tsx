import  { useState } from "react";
import { Header } from "../../widgets/Header/Header";
import {  Footer} from "../../widgets/Footer/Footer";
import {PlaybooksList} from "../../features/playbook-list/ui/PlaybooksList";
import { Container ,Button} from "react-bootstrap";
import { CreatePlaybookModal } from "../../features/create-playbook/ui/CreatePlaybook";
import { usePlaybooks } from "../../features/playbook-list/model/usePlaybook";

export function PlaybooksPage() {   
    const [showModal, setShowModal] = useState(false);
    const { playbooks, reload, loading } = usePlaybooks();
    

    return (
        <>
            <Header/>
            <main >
                <Container fluid className="justify-content-between d-flex align-items-center mb-3">
                    <h1>Playbooks List</h1>
                    <Button variant="primary" onClick={() => setShowModal(true)} >+ Create playbook</Button>
                </Container>
                {loading ? <p>Loading...</p> : <PlaybooksList />}

                <CreatePlaybookModal
                    show={showModal}
                    onClose={() => setShowModal(false)}
                    onCreated={reload}
                />
            </main>
            <Footer/>
        </>
    );
}
