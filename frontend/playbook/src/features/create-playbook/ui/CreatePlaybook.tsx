import { useState } from "react";
import { Modal, Button, Form } from "react-bootstrap";
import { useCreatePlaybook } from "../model/useCreatePlaybook";

interface Props {
  show: boolean;
  onClose: () => void;
  onCreated: () => void;
}

export function CreatePlaybookModal({ show, onClose, onCreated }: Props) {
  const [form, setForm] = useState({
    id: "",
    name: "",
    description: "",
    category: "",
    version: "",
    status: "Active",
    tags: [],
  });

  const { createPlaybook, loading, error } = useCreatePlaybook(() => {
    onCreated();
    onClose();
  });

  function handleChange(
    e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>
  ) {
    const { name, value } = e.target;
    setForm((prev) => ({ ...prev, [name]: value }));
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    await createPlaybook(form);
  }

  return (
    <Modal show={show} onHide={onClose}>
      <Modal.Header closeButton>
        <Modal.Title>Create Playbook</Modal.Title>
      </Modal.Header>
      <Modal.Body>
        <Form onSubmit={handleSubmit}>
            
            <Form.Group>
                <Form.Label>Name</Form.Label>
                <Form.Control name="name" value={form.name} onChange={handleChange} required />
            </Form.Group>

            <Form.Group>
                <Form.Label>Category</Form.Label>
                <Form.Control name="category" value={form.category} onChange={handleChange} required />
            </Form.Group>

            <Form.Group>
                <Form.Label>Version</Form.Label>
                <Form.Control name="version" value={form.version} onChange={handleChange} required />
            </Form.Group>

            <Form.Group>
                <Form.Label>Status</Form.Label>
                <Form.Select name="status" value={form.status} onChange={handleChange}>
                <option>Active</option>
                <option>Inactive</option>
                </Form.Select>
            </Form.Group>

            <Form.Group>
                <Form.Label>Description</Form.Label>
                <Form.Control
                as="textarea"
                rows={3}
                name="description"
                value={form.description}
                onChange={handleChange}
                />
            </Form.Group>

            {error && <p style={{ color: "red" }}>{error}</p>}

            <Button type="submit" disabled={loading} className="mt-3">
                {loading ? "Saving..." : "Create"}
            </Button>
        </Form>
      </Modal.Body>
    </Modal>
  );
}
