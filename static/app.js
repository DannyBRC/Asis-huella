const loginForm = document.getElementById("loginForm");
const registerForm = document.getElementById("registerForm");
const message = document.getElementById("message");

function showMessage(type, text) {
  message.className = type;
  message.textContent = text;
}

if (loginForm) {
  loginForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    const email = document.getElementById("email").value.trim();
    const password = document.getElementById("password").value.trim();

    message.className = "";
    message.style.display = "none";
    message.textContent = "";

    try {
      const response = await fetch("/api/login", {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify({
          email: email,
          password: password
        })
      });

      const data = await response.json();

      if (!response.ok) {
        showMessage("error", data.error);
        return;
      }

      localStorage.setItem("token", data.token);
      localStorage.setItem("role", data.role);
      localStorage.setItem("name", data.name);

      showMessage("success", "Inicio de sesión exitoso. Bienvenido: " + data.name);

    } catch (error) {
      showMessage("error", "No se pudo conectar con el servidor.");
    }
  });
}

if (registerForm) {
  registerForm.addEventListener("submit", async function (event) {
    event.preventDefault();

    const name = document.getElementById("name").value.trim();
    const email = document.getElementById("email").value.trim();
    const phone = document.getElementById("phone").value.trim();
    const studentName = document.getElementById("studentName").value.trim();
    const studentCode = document.getElementById("studentCode").value.trim();
    const password = document.getElementById("password").value.trim();

    message.className = "";
    message.style.display = "none";
    message.textContent = "";

    try {
      const response = await fetch("/api/register", {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify({
          name: name,
          email: email,
          phone: phone,
          studentName: studentName,
          studentCode: studentCode,
          password: password
        })
      });

      const data = await response.json();

      if (!response.ok) {
        showMessage("error", data.error);
        return;
      }

      showMessage("success", "Registro exitoso. Ahora puede iniciar sesión.");

      setTimeout(function () {
        window.location.href = "index.html";
      }, 1800);

    } catch (error) {
      showMessage("error", "No se pudo conectar con el servidor.");
    }
  });
}