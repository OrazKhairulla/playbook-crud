import { Modal, Button , Form} from "react-bootstrap";
import { useState } from "react";

export function CreatePlaybookModal(){
const [show, setShow] = useState(false);

const handleClose = () => setShow(false);
const handleShow = () => setShow(true);

    return(
        <Modal
        show={show}
        onHide={handleClose}
        backdrop="static"
        keyboard={false}
        >
            <Modal.Header closeButton>
                <Modal.Title>Playbook</Modal.Title>
            </Modal.Header>
            <Modal.Body>
               <Form>
                <Form.Group className="mb-3" controlId="formBasicEmail">
                    <Form.Label>
                        
                    </Form.Label>
                </Form.Group>
               </Form>
            </Modal.Body>
            <Modal.Footer>
                <Button variant="secondary" onClick={handleClose}>
                    Close
                </Button>
                <Button variant="primary">Create</Button>
            </Modal.Footer>
      </Modal>
    );
}