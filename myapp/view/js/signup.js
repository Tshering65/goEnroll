function signUp() {
    var password = document.getElementById("pw1").value;
    var confirmPassword = document.getElementById("pw2").value;

    console.log("Password:", password);
    console.log("Confirm:", confirmPassword);

    if (password !== confirmPassword) {
        alert("PASSWORD doesn't match!");
        return;
    }

    var _data = {
        firstname: document.getElementById("fname").value,
        lastname: document.getElementById("lname").value,
        email: document.getElementById("email").value,
        password: password
    };

    fetch('/signup', {
        method: "POST",
        body: JSON.stringify(_data),
        headers: {"Content-type": "application/json; charset=UTF-8"}
    })
    .then(response => {
        if (response.status == 201) {
            window.open("login.html", "_self");
        }
    });
}