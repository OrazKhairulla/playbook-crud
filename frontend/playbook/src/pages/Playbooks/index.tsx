import { Header } from "../../widgets/Header/Header";
import {  Footer} from "../../widgets/Footer/Footer";
import {PlaybooksList} from "../../widgets/PlaybooksList/PlaybooksList";
import { Container ,Button} from "react-bootstrap";

export function PlaybooksPage() {
    return (
        <>
            <Header/>
            <main >
                <Container fluid className="justify-content-between d-flex align-items-center mb-3">
                    <h1>Playbooks List</h1>
                    <Button variant="primary">+ Create playbook</Button>
                </Container>
                <PlaybooksList/>
            </main>
            <Footer/>
        </>
    );
}
