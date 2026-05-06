import React, { useState } from "react";
import "../styles/ProductForm.css";
import type { Product } from "../types";

type Props = {
  onAdd: (name: string, quantity: number) => void;
  editingProduct: Product | null;
};

function ProductForm({ onAdd, editingProduct }: Props) {
  const [name, setName] = useState(editingProduct?.name || "");
  const [quantity, setQuantity] = useState(editingProduct?.quantity || 0);
  const [error, setError] = useState("");

  const handleSubmit = (e: React.SubmitEvent<HTMLFormElement>) => {
    e.preventDefault();

    // validate
    if (!name.trim()) {
      setError("Product name is required");
      return;
    }

    if (quantity < 0) {
      setError("Quantity must be >= 0");
      return;
    }

    onAdd(name, quantity);

    setName("");
    setQuantity(0);
    setError("");
  };

  return (
    <form className="product-form" onSubmit={handleSubmit}>
      <h2>{editingProduct ? "Update Product" : "Add Product"}</h2>

      {error && <p className="error-text">{error}</p>}

      <input
        type="text"
        placeholder="Product name"
        value={name}
        onChange={(e) => {
          setName(e.target.value);
          setError("");
        }}
      />

      <input
        type="number"
        placeholder="Quantity"
        value={quantity}
        onChange={(e) => {
          setQuantity(Number(e.target.value));
          setError("");
        }}
      />

      <button type="submit">
        {editingProduct ? "Update Product" : "Add Product"}
      </button>
    </form>
  );
}

export default ProductForm;
