
data class Student(val name: String, val percentage: Double)

fun main() {
    val students = listOf(
        Student("Anuj", 82.5),
        Student("Ravi", 35.0),
        Student("Mohit", 67.0),
        Student("Anik", 48.5)
    )

    println("Passed: " + students.filter { it.percentage >= 40 }.map { it.name })

    println("Sorted: " + students.sortedByDescending { it.percentage }.map { it.name })

    println("Average: " + students.map { it.percentage }.average())

    val groups = students.groupBy {
        if (it.percentage >= 40) "Pass" else "Fail"
    }

    println("Pass: ${groups["Pass"]?.size ?: 0}")
    println("Fail: ${groups["Fail"]?.size ?: 0}")
}
