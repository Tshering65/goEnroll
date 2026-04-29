window.addEventListener("load", function() {
    fetch('/students')
    .then(response => response.text())
    .then(data =>  getStudents(data))

    fetch('/courses')
    .then(response => response.text())
    .then(data => getCourses(data))

    fetch('/enrolls')
    .then(response => response.text())
    .then(data => getAllEnroll(data))
})

function getStudents(data) {
    const students = []; // to store all student IDs
    const allStudents = JSON.parse(data);

    // add student IDs to the array
    allStudents.forEach(stud => {
        students.push(stud.stdid);
    });

    // get the select input field
    const select = document.getElementById("sid");

    // (optional) clear existing options to avoid duplicates
    select.innerHTML = "";

    // create and append option elements
    for (let i = 0; i < students.length; i++) {
        const sid = students[i];
        const option = document.createElement("option");

        option.textContent = sid;
        option.value = sid;

        select.appendChild(option);
    }
}

function getCourses(data){
    const courses = []; // to store all course IDs
    const allCourses = JSON.parse(data);

    // add course IDs to the array
    allCourses.forEach(course => {
        courses.push(course.cid);
    });

    var option = "";
    for (var i = 0; i < courses.length; i++) {
        option += "<option value='" + courses[i] + "'>" + courses[i] + "</option>";
    }
    document.getElementById("cid").innerHTML = option;
}

function addEnroll() {
    const _data = {
        stdid: parseInt(document.getElementById("sid").value),
        cid: document.getElementById("cid").value
    };

    const sid = _data.stdid;
    const cid = _data.cid;

    if (isNaN(sid) || cid === "") {
        alert("Please select both student and course.");
        return;
    }

    fetch('/enroll', {
        method: "POST",
        body: JSON.stringify(_data),
        headers: { "Content-type": "application/json; charset=UTF-8" }
    })
    .then(response => {
        if (response.ok) {
            return fetch('/enroll/' + sid + '/' + cid);
        } else {
            throw new Error(response.statusText);
        }
    })
    .then(response => response.text())
    .then(data => getEnrolled(data))
    .catch(e => {
        if (e.message === "Forbidden") {
            alert("Duplicate entry!");
        } else {
            alert(e);
        }
    });

    resetFields();
}

function resetFields() {
    document.getElementById("sid").value = "";
    document.getElementById("cid").value = "";
}

function getEnrolled(data){
    const enrolled = JSON.parse(data);
    showTable(enrolled);
}

function showTable(enrolled) {
    // Find the table element
    const table = document.getElementById("myTable");

    // Create a new row at the end
    const row = table.insertRow(table.length);

    // Insert cells based on header count
    const td = [];
    for (let i = 0; i < table.rows[0].cells.length; i++) {
        td[i] = row.insertCell(i);
    }
    // Fill data into cells
    td[0].innerHTML = enrolled.stdid;
    td[1].innerHTML = enrolled.cid;
    td[2].innerHTML = enrolled.date.split("T")[0]; // show only date

    td[3].innerHTML =
        '<input type="button" onclick="deleteEnroll(this)" value="Delete" id="button-1">';
}

function getAllEnroll(data){
    const allenroll = JSON.parse(data);
    allenroll.forEach(enroll => {
        showTable(enroll);
    });
}

const deleteEnroll = async (r) => {
    if (confirm('Are you sure you want to DELETE this?')) {

        let selectedRow = r.parentElement.parentElement;
        let sid = selectedRow.cells[0].innerHTML;
        let cid = selectedRow.cells[1].innerHTML;

        fetch('/enroll/' + sid + "/" + cid, {
            method: "DELETE",
            headers: {
                "Content-type": "application/json; charset=UTF-8"
            }
        })
        .then(response => {
            if (response.ok) {
                let rowIndex = selectedRow.rowIndex; // index starts from 0
                if (rowIndex > 0) {
                    document.getElementById("myTable").deleteRow(rowIndex);
                }
            } else {
                throw new Error(response.statusText);
            }
        })
        .catch(error => {
            alert(error);
        });
    }
};


