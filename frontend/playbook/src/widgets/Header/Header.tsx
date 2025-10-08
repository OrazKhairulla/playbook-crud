import { Container, Nav, Navbar, Row,Col } from "react-bootstrap";
import { PlayCircle } from "react-bootstrap-icons";


export function Header(){
    return (
        <header>
            <Container fluid>
                <Row className="d-flex align-items-center justify-content-between">
                    <Col md={4}>
                        <PlayCircle fontSize={20}/>
                    </Col>
                    <Col md={8} className="d-flex align-items-center justify-content-end gap-3">
                        <HeaderNavbar/>
                    </Col>
                </Row>
            </Container>
       </header> 
    );
}

function HeaderNavbar() {
    return (
        <div>
            <Navbar expand="lg">
                <Navbar.Collapse id="basic-navbar-nav">
                    <Nav>
                        <Nav.Link href="#home">Home</Nav.Link>
                        <Nav.Link href="#playbooks">Playbooks</Nav.Link>
                        <Nav.Link href="#settings">Settings</Nav.Link>
                        <Nav.Link href="#manual">Manual</Nav.Link>
                    </Nav>
                </Navbar.Collapse>
            </Navbar>
        </div>
    );
}