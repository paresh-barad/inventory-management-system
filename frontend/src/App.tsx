import { useEffect, useState, useCallback } from "react";
import ProductForm from "./components/ProductForm";
import ProductList from "./components/ProductList";
import type { Product } from "./types";
import "./styles/App.css";

const API_URL = "http://localhost:8080";

function App() {
  const [products, setProducts] = useState<Product[]>([]);
  const [editingProduct, setEditingProduct] = useState<Product | null>(null);
  const [search, setSearch] = useState("");
  const [sort, setSort] = useState("");

  const fetchProducts = useCallback(
    async (searchValue = search, sortValue = sort) => {
      try {
        let url = `${API_URL}/products`;

        const params = new URLSearchParams();
        if (searchValue) {
          params.append("name", searchValue);
        }

        if (sortValue) {
          params.append("sort", sortValue);
        }
        const query = params.toString();
        if (query) {
          url += `?${query}`;
        }

        const res = await fetch(url);
        const data = await res.json();

        setProducts(data);
      } catch (err) {
        console.error("Error fetching products", err);
      }
    },
    [search, sort],
  );

  const addUpdateProduct = async (name: string, quantity: number) => {
    try {
      if (editingProduct) {
        await fetch(`${API_URL}/products/${editingProduct.id}`, {
          method: "PUT",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify({
            name,
            quantity,
          }),
        });

        setEditingProduct(null);
      } else {
        await fetch(`${API_URL}/products`, {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify({
            name,
            quantity,
          }),
        });
      }

      fetchProducts();
    } catch (err) {
      console.error("Error saving product", err);
    }
  };

  const deleteProduct = async (id: string) => {
    try {
      await fetch(`${API_URL}/products/${id}`, {
        method: "DELETE",
      });

      setProducts((prev) => prev.filter((p) => p.id !== id));
    } catch (err) {
      console.error("Error deleting product", err);
    }
  };

  useEffect(() => {
    const loadProducts = async () => {
      await fetchProducts();
    };

    loadProducts();
  }, [fetchProducts]);

  return (
    <div className="app-container">
      <h1 className="app-title">Inventory Dashboard</h1>

      <ProductForm
        onAdd={addUpdateProduct}
        editingProduct={editingProduct}
        key={editingProduct?.id || "create"}
      />

      <div className="filter-container">
        <input
          type="text"
          placeholder="Search by name"
          value={search}
          onChange={(e) => {
            const value = e.target.value;
            setSearch(value);
            fetchProducts(value, sort);
          }}
          className="search-input"
        />

        <select
          value={sort}
          onChange={(e) => {
            const value = e.target.value;
            setSort(value);
            fetchProducts(search, value);
          }}
          className="sort-select"
        >
          <option value="">No Sort</option>
          <option value="quantity">Quantity (Low to High)</option>
        </select>
      </div>

      <ProductList
        products={products}
        onDelete={deleteProduct}
        onEdit={setEditingProduct}
      />
    </div>
  );
}

export default App;
