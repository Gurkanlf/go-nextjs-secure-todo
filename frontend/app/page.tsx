"use client";

import { useEffect, useState } from "react";

interface Todo {
  id: number;
  title: string;
  description: string;
  is_completed: boolean;
  created_at: string;
}

export default function Home() {
  const [token, setToken] = useState<string | null>(null);
  const [isLoginView, setIsLoginView] = useState(true); // Login ve Register ekranı arasında geçiş için
  
  const [authUsername, setAuthUsername] = useState("");
  const [authPassword, setAuthPassword] = useState("");
  const [authError, setAuthError] = useState("");
  const [authMessage, setAuthMessage] = useState("");

  const [todos, setTodos] = useState<Todo[]>([]);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    const savedToken = localStorage.getItem("todo_token");
    if (savedToken) {
      setToken(savedToken);
    }
  }, []);

  useEffect(() => {
    if (token) {
      fetchTodos(token);
    }
  }, [token]);


  const handleAuthSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setAuthError("");
    setAuthMessage("");

    const endpoint = isLoginView ? "login" : "register";

    try {
      const res = await fetch(`http://localhost:8080/${endpoint}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username: authUsername, password: authPassword }),
      });

      const data = await res.json();

      if (!res.ok) {
        setAuthError(data.error || "Bir hata oluştu.");
        return;
      }

      if (isLoginView) {
        localStorage.setItem("todo_token", data.token);
        setToken(data.token);
        // Formu temizle
        setAuthUsername("");
        setAuthPassword("");
      } else {
        setAuthMessage("Kayıt başarılı! Şimdi giriş yapabilirsiniz.");
        setIsLoginView(true);
        setAuthPassword("");
      }
    } catch (err) {
      setAuthError("Sunucuya bağlanılamadı.");
    }
  };

  const handleLogout = () => {
    localStorage.removeItem("todo_token");
    setToken(null);
    setTodos([]);
  };


  const fetchTodos = async (currentToken: string) => {
    setLoading(true);
    try {
      const res = await fetch("http://localhost:8080/todos", {
        headers: { Authorization: `Bearer ${currentToken}` }, 
      });
      if (res.status === 401) {
        handleLogout(); 
        return;
      }
      const data = await res.json();
      setTodos(Array.isArray(data) ? data : []);
    } catch (error) {
      console.error("Veriler çekilirken hata oluştu:", error);
    } finally {
      setLoading(false);
    }
  };

  const handleCreateTodo = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim() || !token) return;

    try {
      const res = await fetch("http://localhost:8080/todos", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`, 
        },
        body: JSON.stringify({ title, description }),
      });

      if (res.ok) {
        setTitle("");
        setDescription("");
        fetchTodos(token);
      }
    } catch (error) {
      console.error("Ekleme yapılırken hata oluştu:", error);
    }
  };

  const toggleTodo = async (todo: Todo) => {
    if (!token) return;
    try {
      const res = await fetch(`http://localhost:8080/todos/${todo.id}`, {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({
          title: todo.title,
          description: todo.description,
          is_completed: !todo.is_completed,
        }),
      });

      if (res.ok) {
        fetchTodos(token);
      }
    } catch (error) {
      console.error("Güncelleme yapılırken hata oluştu:", error);
    }
  };

  const handleDeleteTodo = async (id: number) => {
    if (!token || !confirm("Bu görevi silmek istediğinize emin misiniz?")) return;

    try {
      const res = await fetch(`http://localhost:8080/todos/${id}`, {
        method: "DELETE",
        headers: { Authorization: `Bearer ${token}` },
      });

      if (res.ok) {
        fetchTodos(token);
      }
    } catch (error) {
      console.error("Silme işlemi yapılırken hata oluştu:", error);
    }
  };

  if (!token) {
    return (
      <main className="min-h-screen bg-gray-900 text-gray-100 flex items-center justify-center p-4">
        <div className="w-full max-w-md bg-gray-800 p-8 rounded-lg shadow-lg border border-gray-700">
          <h1 className="text-2xl font-bold text-center text-blue-400 mb-6">
            {isLoginView ? "Enterprise Platform'a Giriş Yap" : "Yeni Hesap Oluştur"}
          </h1>

          {authError && <div className="bg-red-900/50 border border-red-500 text-red-200 p-3 rounded mb-4 text-sm">{authError}</div>}
          {authMessage && <div className="bg-green-900/50 border border-green-500 text-green-200 p-3 rounded mb-4 text-sm">{authMessage}</div>}

          <form onSubmit={handleAuthSubmit} className="space-y-4">
            <div>
              <label className="block text-sm text-gray-400 mb-1">Kullanıcı Adı</label>
              <input
                type="text"
                required
                value={authUsername}
                onChange={(e) => setAuthUsername(e.target.value)}
                className="w-full p-2.5 rounded bg-gray-700 border border-gray-600 text-white focus:outline-none focus:border-blue-500"
              />
            </div>
            <div>
              <label className="block text-sm text-gray-400 mb-1">Şifre</label>
              <input
                type="password"
                required
                value={authPassword}
                onChange={(e) => setAuthPassword(e.target.value)}
                className="w-full p-2.5 rounded bg-gray-700 border border-gray-600 text-white focus:outline-none focus:border-blue-500"
              />
            </div>
            <button type="submit" className="w-full bg-blue-600 hover:bg-blue-700 text-white font-bold py-2.5 rounded transition">
              {isLoginView ? "Giriş Yap" : "Kayıt Ol"}
            </button>
          </form>

          <div className="mt-6 text-center text-sm text-gray-400">
            {isLoginView ? "Henüz hesabınız yok mu?" : "Zaten üye misiniz?"}{" "}
            <button onClick={() => { setIsLoginView(!isLoginView); setAuthError(""); setAuthMessage(""); }} className="text-blue-400 hover:underline font-medium ml-1">
              {isLoginView ? "Kayıt Olun" : "Giriş Yapın"}
            </button>
          </div>
        </div>
      </main>
    );
  }

  return (
    <main className="min-h-screen bg-gray-900 text-gray-100 flex flex-col items-center p-8">
      <div className="w-full max-w-2xl">
        {/* Üst Bar */}
        <div className="flex justify-between items-center mb-8 pb-4 border-b border-gray-800">
          <h1 className="text-2xl font-bold text-blue-400">Enterprise To-Do</h1>
          <button onClick={handleLogout} className="bg-red-950 text-red-300 hover:bg-red-900 px-4 py-1.5 rounded text-sm font-semibold transition">
            Oturumu Kapat
          </button>
        </div>

        {/* YENİ TO-DO EKLEME FORMU */}
        <form onSubmit={handleCreateTodo} className="bg-gray-800 p-6 rounded-lg shadow-md mb-8 space-y-4">
          <h2 className="text-xl font-semibold text-gray-200">Yeni Görev Ekle</h2>
          <div>
            <input
              type="text"
              placeholder="Görev Başlığı"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              className="w-full p-2 rounded bg-gray-700 border border-gray-600 focus:outline-none focus:border-blue-500 text-white"
            />
          </div>
          <div>
            <textarea
              placeholder="Görev Açıklaması"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              className="w-full p-2 rounded bg-gray-700 border border-gray-600 focus:outline-none focus:border-blue-500 text-white h-20"
            />
          </div>
          <button type="submit" className="w-full bg-blue-600 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded transition">
            Görevi Kaydet
          </button>
        </form>

        <div className="space-y-4">
          <h2 className="text-xl font-semibold text-gray-200 mb-4">Görevlerim</h2>
          
          {loading ? (
            <p className="text-gray-400 text-center">Yükleniyor...</p>
          ) : todos.length === 0 ? (
            <p className="text-gray-400 text-center">Henüz hiç görev eklenmemiş. Harika bir gün!</p>
          ) : (
            todos.map((todo) => (
              <div key={todo.id} className="bg-gray-800 p-4 rounded-lg shadow border border-gray-700 flex justify-between items-center transition hover:border-gray-600">
                <div className="flex-1 pr-4">
                  <h3 className={`text-lg font-medium break-all ${todo.is_completed ? "line-through text-gray-500" : "text-white"}`}>
                    {todo.title}
                  </h3>
                  {todo.description && <p className="text-gray-400 text-sm mt-1 break-all">{todo.description}</p>}
                </div>
                <div className="flex items-center space-x-2 flex-shrink-0">
                  <button onClick={() => toggleTodo(todo)} className={`px-3 py-1.5 rounded text-sm font-semibold transition ${todo.is_completed ? "bg-amber-950 text-amber-300 hover:bg-amber-900" : "bg-green-950 text-green-300 hover:bg-green-900"}`}>
                    {todo.is_completed ? "Geri Al" : "Tamamla"}
                  </button>
                  <button onClick={() => handleDeleteTodo(todo.id)} className="px-3 py-1.5 rounded text-sm font-semibold bg-red-950 text-red-300 hover:bg-red-900 transition">
                    Sil
                  </button>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
    </main>
  );
}
