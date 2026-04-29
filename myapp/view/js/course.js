window.onload = function () {
    getAllCourses();
};

// -------------------- ADD COURSE --------------------
function addCourse() {
    var cid = document.getElementById("cid").value.trim();
    var cname = document.getElementById("cname").value.trim();

    // 🚫 VALIDATION
    if (cid === "" || cname === "") {
        alert("Course ID and Course Name cannot be empty!");
        return; // stop execution
    }

    var data = {
        cid: cid,
        coursename: cname
    };

    fetch("/course/add", {
        method: "POST",
        body: JSON.stringify(data),
        headers: {
            "Content-Type": "application/json"
        }
    })
    .then(res => res.json())
    .then(data => {
        alert(data.status || data.error);
        getAllCourses();

        // ✅ optional: clear fields after success
        document.getElementById("cid").value = "";
        document.getElementById("cname").value = "";
    })
    .catch(err => console.log(err));
}

// -------------------- GET ALL COURSES --------------------
function getAllCourses() {
    fetch("/courses")
    .then(res => res.json())
    .then(data => {
        showCourses(data);
    })
    .catch(err => console.log(err));
}

// -------------------- SHOW COURSES --------------------
function showCourses(data) {
    var table = document.getElementById("myTable");

    table.innerHTML = `
        <tr>
            <th>Course ID</th>
            <th>Course Name</th>
            <th>Update</th>
            <th>Delete</th>
        </tr>
    `;

    data.forEach(course => {
        var row = table.insertRow();

        row.insertCell(0).innerHTML = course.cid;
        row.insertCell(1).innerHTML = course.coursename;

        // UPDATE
        row.insertCell(2).innerHTML =
            `<button onclick="updateCourse('${course.cid}')" id="button-2"
                style="width:100%; margin:0;">Update</button>`;

        // DELETE
        row.insertCell(3).innerHTML =
            `<button onclick="deleteCourse('${course.cid}')" id="button-1"
                style="width:100%; margin:0;">Delete</button>`;
            });
}

// -------------------- UPDATE COURSE --------------------
function updateCourse(cid) {
    var newName = prompt("Enter new course name:");

    if (!newName) return;

    var data = {
        coursename: newName
    };

    fetch("/course/" + cid, {
        method: "PUT",
        body: JSON.stringify(data),
        headers: {
            "Content-Type": "application/json"
        }
    })
    .then(res => res.json())
    .then(data => {
        alert(data.status || "Course updated");
        getAllCourses();
    })
    .catch(err => console.log(err));
}

// -------------------- DELETE COURSE --------------------
function deleteCourse(cid) {
    fetch("/course/" + cid, {
        method: "DELETE"
    })
    .then(res => res.json())
    .then(data => {
        alert(data.status || data.error);
        getAllCourses();
    })
    .catch(err => console.log(err));
}