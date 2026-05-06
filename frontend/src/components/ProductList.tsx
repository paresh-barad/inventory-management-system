import type { Product } from "../types";
import "../styles/ProductList.css";

type Props = {
  products: Product[];
  onDelete: (id: string) => void;
  onEdit: (product: Product) => void;
};

function ProductList({ products, onDelete, onEdit }: Props) {
  return (
    <div className="product-list">
      <h2>Product List</h2>

      {products.length === 0 && (
        <p className="empty-text">No products available</p>
      )}

      <ul>
        {products.map((p) => (
          <li key={p.id} className="product-item">
            <div className="product-info">
              <strong>{p.name}</strong>

              <span className="divider">|</span>

              <small>Qty: {p.quantity}</small>
            </div>

            <div className="action-buttons">
              <button onClick={() => onEdit(p)}>Edit</button>

              <button onClick={() => onDelete(p.id)}>Delete</button>
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}

export default ProductList;
