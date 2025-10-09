import { Footer } from "../../widgets/Footer/Footer";
import { Header } from "../../widgets/Header/Header";
import { Container } from"react-bootstrap";

export function HomePage() {
    return (
        <>
            <Header/>
            <main >  
                <Container fluid className="h-100">
                    <h1  className="text-center">
                        Welcome to Playbook!
                    </h1>
                </Container>
            </main>
            <Footer/>
        </>
    );
}
