import { FormEvent, useEffect, useState } from "react";
import "./App.css";

const API = "http://localhost:8080/api/v1";
const TENANT_ID = "d891fb1c-3b55-4a29-ba32-f5c4b116a6a6";

type Product = {
  id: string;
  tenantId: string;
  name: string;
  description: string;
  price: number;
  status: string;
};

type Order = {
  id: string;
  tenantId: string;
  customerId: string;
  status: string;
  totalAmount: number;
  createdAt: string;
};

type Customer = {
  id: string;
  email: string;
  firstName: string;
  lastName: string;
};

function App() {
  const [customer, setCustomer] = useState<Customer | null>(null);
  const [token, setToken] = useState("");
  const [products, setProducts] = useState<Product[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [cart, setCart] = useState<Record<string, number>>({});
  const [page, setPage] = useState<"login" | "register" | "shop" | "orders">(
    "login",
  );
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState("");

  useEffect(() => {
    const savedToken = localStorage.getItem("customerToken");
    const savedCustomer = localStorage.getItem("customer");

    if (savedToken && savedCustomer) {
      setToken(savedToken);
      setCustomer(JSON.parse(savedCustomer));
      setPage("shop");
    }
  }, []);

  useEffect(() => {
    if (token && page === "shop") {
      loadProducts();
    }

    if (token && page === "orders") {
      loadOrders();
    }
  }, [token, page]);

  async function loadProducts() {
    try {
      const response = await fetch(
        `${API}/catalog/products?tenantId=${TENANT_ID}`,
      );

      if (!response.ok) {
        throw new Error("Failed to load products");
      }

      const data = await response.json();
      setProducts(Array.isArray(data) ? data : []);
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Failed to load products");
    }
  }

  async function loadOrders() {
    try {
      const response = await fetch(`${API}/orders`, {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });

      if (!response.ok) {
        throw new Error("Failed to load orders");
      }

      const data = await response.json();
      setOrders(Array.isArray(data) ? data : []);
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Failed to load orders");
    }
  }

  async function login(email: string, password: string) {
    setLoading(true);
    setMessage("");

    try {
      const response = await fetch(`${API}/customers/login`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ email, password }),
      });

      if (!response.ok) {
        throw new Error(await response.text());
      }

      const data = await response.json();

      const loggedInCustomer: Customer = {
        id: data.id ?? "",
        email,
        firstName: data.firstName ?? "",
        lastName: data.lastName ?? "",
      };

      localStorage.setItem("customerToken", data.accessToken);
      localStorage.setItem("customer", JSON.stringify(loggedInCustomer));

      setToken(data.accessToken);
      setCustomer(loggedInCustomer);
      setPage("shop");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Login failed");
    } finally {
      setLoading(false);
    }
  }

  async function register(
    email: string,
    password: string,
    firstName: string,
    lastName: string,
  ) {
    setLoading(true);
    setMessage("");

    try {
      const response = await fetch(`${API}/customers/register`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          email,
          password,
          firstName,
          lastName,
        }),
      });

      if (!response.ok) {
        throw new Error(await response.text());
      }

      setMessage("Account created. Please log in.");
      setPage("login");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Registration failed");
    } finally {
      setLoading(false);
    }
  }

  function addToCart(productId: string) {
    setCart((current) => ({
      ...current,
      [productId]: (current[productId] ?? 0) + 1,
    }));
  }

  function removeFromCart(productId: string) {
    setCart((current) => {
      const next = { ...current };

      if (!next[productId]) {
        return next;
      }

      next[productId] -= 1;

      if (next[productId] <= 0) {
        delete next[productId];
      }

      return next;
    });
  }

  async function checkout() {
    const items = Object.entries(cart).map(([productId, quantity]) => ({
      productId,
      quantity,
    }));

    if (items.length === 0) {
      setMessage("Your cart is empty.");
      return;
    }

    setLoading(true);
    setMessage("");

    try {
      const response = await fetch(`${API}/orders`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({
          tenantId: TENANT_ID,
          items,
        }),
      });

      if (!response.ok) {
        throw new Error(await response.text());
      }

      const order = await response.json();

      setCart({});
      setMessage(
        `Order ${order.id.slice(0, 8)} created successfully — ₹${Number(
          order.totalAmount,
        ).toFixed(2)}`,
      );

      setPage("orders");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Checkout failed");
    } finally {
      setLoading(false);
    }
  }

  function logout() {
    localStorage.removeItem("customerToken");
    localStorage.removeItem("customer");

    setToken("");
    setCustomer(null);
    setCart({});
    setOrders([]);
    setPage("login");
  }

  const cartItems = products.filter((product) => cart[product.id]);

  const cartTotal = cartItems.reduce(
    (total, product) => total + product.price * (cart[product.id] ?? 0),
    0,
  );

  if (!customer || !token) {
    return (
      <AuthScreen
        page={page === "register" ? "register" : "login"}
        loading={loading}
        message={message}
        onLogin={login}
        onRegister={register}
        onSwitch={(next) => {
          setMessage("");
          setPage(next);
        }}
      />
    );
  }

  return (
    <div className="app">
      <header className="navbar">
        <div>
          <h1>MarketPlace</h1>
          <span className="subtitle">Simple. Fast. Local.</span>
        </div>

        <nav>
          <button
            className={page === "shop" ? "nav-button active" : "nav-button"}
            onClick={() => setPage("shop")}
          >
            Shop
          </button>

          <button
            className={page === "orders" ? "nav-button active" : "nav-button"}
            onClick={() => setPage("orders")}
          >
            My Orders
          </button>

          <button className="nav-button" onClick={logout}>
            Logout
          </button>
        </nav>
      </header>

      <main className="container">
        <div className="welcome">
          <div>
            <h2>
              Welcome{customer.firstName ? `, ${customer.firstName}` : ""}
            </h2>
            <p>Find something you like and place your order.</p>
          </div>

          <div className="cart-summary">
            🛒 {Object.values(cart).reduce((a, b) => a + b, 0)} items
          </div>
        </div>

        {message && <div className="message">{message}</div>}

        {page === "shop" && (
          <div className="shop-layout">
            <section>
              <div className="section-heading">
                <h2>Products</h2>
                <button className="secondary" onClick={loadProducts}>
                  Refresh
                </button>
              </div>

              <div className="products">
                {products.map((product) => (
                  <article className="product-card" key={product.id}>
                    <div className="product-image">🛍️</div>

                    <div className="product-content">
                      <span className="status">Available</span>

                      <h3>{product.name}</h3>

                      <p>{product.description}</p>

                      <div className="product-footer">
                        <strong>₹{product.price.toFixed(2)}</strong>

                        <button
                          className="primary"
                          onClick={() => addToCart(product.id)}
                        >
                          Add to cart
                        </button>
                      </div>
                    </div>
                  </article>
                ))}

                {products.length === 0 && (
                  <div className="empty">
                    No products available.
                  </div>
                )}
              </div>
            </section>

            <aside className="cart">
              <h2>Your Cart</h2>

              {cartItems.length === 0 ? (
                <div className="empty-cart">
                  <div>🛒</div>
                  <p>Your cart is empty.</p>
                  <small>Add a product to get started.</small>
                </div>
              ) : (
                <>
                  {cartItems.map((product) => (
                    <div className="cart-item" key={product.id}>
                      <div>
                        <strong>{product.name}</strong>
                        <span>
                          ₹{product.price.toFixed(2)} × {cart[product.id]}
                        </span>
                      </div>

                      <div className="quantity">
                        <button onClick={() => removeFromCart(product.id)}>
                          −
                        </button>

                        <span>{cart[product.id]}</span>

                        <button onClick={() => addToCart(product.id)}>
                          +
                        </button>
                      </div>
                    </div>
                  ))}

                  <div className="cart-total">
                    <span>Total</span>
                    <strong>₹{cartTotal.toFixed(2)}</strong>
                  </div>

                  <button
                    className="checkout"
                    disabled={loading}
                    onClick={checkout}
                  >
                    {loading ? "Processing..." : "Place Order"}
                  </button>
                </>
              )}
            </aside>
          </div>
        )}

        {page === "orders" && (
          <section>
            <div className="section-heading">
              <div>
                <h2>My Orders</h2>
                <p>Track your recent purchases.</p>
              </div>

              <button className="secondary" onClick={loadOrders}>
                Refresh
              </button>
            </div>

            {orders.length === 0 ? (
              <div className="empty orders-empty">
                <h3>No orders yet</h3>
                <p>Your completed purchases will appear here.</p>
                <button className="primary" onClick={() => setPage("shop")}>
                  Start Shopping
                </button>
              </div>
            ) : (
              <div className="orders">
                {orders.map((order) => (
                  <article className="order-card" key={order.id}>
                    <div>
                      <span className="order-label">Order</span>
                      <strong>#{order.id.slice(0, 8)}</strong>
                    </div>

                    <div>
                      <span className="order-label">Date</span>
                      <span>
                        {new Date(order.createdAt).toLocaleDateString()}
                      </span>
                    </div>

                    <div>
                      <span className="order-label">Status</span>
                      <span className="order-status">{order.status}</span>
                    </div>

                    <div>
                      <span className="order-label">Total</span>
                      <strong>₹{order.totalAmount.toFixed(2)}</strong>
                    </div>
                  </article>
                ))}
              </div>
            )}
          </section>
        )}
      </main>
    </div>
  );
}

type AuthScreenProps = {
  page: "login" | "register";
  loading: boolean;
  message: string;
  onLogin: (email: string, password: string) => void;
  onRegister: (
    email: string,
    password: string,
    firstName: string,
    lastName: string,
  ) => void;
  onSwitch: (page: "login" | "register") => void;
};

function AuthScreen({
  page,
  loading,
  message,
  onLogin,
  onRegister,
  onSwitch,
}: AuthScreenProps) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");

  function submit(event: FormEvent) {
    event.preventDefault();

    if (page === "login") {
      onLogin(email, password);
      return;
    }

    onRegister(email, password, firstName, lastName);
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div className="brand">
          <div className="brand-icon">🛍️</div>
          <h1>MarketPlace</h1>
          <p>Everything you need, in one place.</p>
        </div>

        <div className="tabs">
          <button
            className={page === "login" ? "tab active" : "tab"}
            onClick={() => onSwitch("login")}
          >
            Login
          </button>

          <button
            className={page === "register" ? "tab active" : "tab"}
            onClick={() => onSwitch("register")}
          >
            Create Account
          </button>
        </div>

        <form onSubmit={submit}>
          {page === "register" && (
            <div className="form-row">
              <label>
                First name
                <input
                  value={firstName}
                  onChange={(event) => setFirstName(event.target.value)}
                  placeholder="First name"
                />
              </label>

              <label>
                Last name
                <input
                  value={lastName}
                  onChange={(event) => setLastName(event.target.value)}
                  placeholder="Last name"
                />
              </label>
            </div>
          )}

          <label>
            Email
            <input
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              placeholder="you@example.com"
              required
            />
          </label>

          <label>
            Password
            <input
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="••••••••"
              required
            />
          </label>

          {message && <div className="message">{message}</div>}

          <button className="primary full" disabled={loading}>
            {loading
              ? "Please wait..."
              : page === "login"
                ? "Login"
                : "Create Account"}
          </button>
        </form>
      </div>
    </div>
  );
}

export default App;