import { Container, Nav, Navbar, Row,Col } from "react-bootstrap";
import {PlayCircle } from "react-bootstrap-icons";
import {Link} from "react-router-dom";


export function Header(){
    return (
        <header className="bg-secondary">
            <Container fluid>
                <Row className="d-flex align-items-center justify-content-between bg" >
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
                        <Nav.Link as={Link} to='/'>Home</Nav.Link>
                        <Nav.Link as={Link} to='/playbooks' >Playbooks</Nav.Link>
                        <Nav.Link href="#settings">Settings</Nav.Link>
                        <Nav.Link href="#manual">Manual</Nav.Link>
                    </Nav>
                </Navbar.Collapse>
            </Navbar>
        </div>
    );
}

