package evaluator

import (
	"fmt"
	"io"
	"math"

	"goscript/ast"
	"goscript/object"
)

// Eval recursively evaluates an AST node and returns the runtime object produced.
func Eval(node ast.Node, env *object.Environment, out io.Writer) object.Object {
	switch node := node.(type) {
	case *ast.Program:
		return evalProgram(node, env, out)
	case *ast.ExpressionStatement:
		return Eval(node.Expression, env, out)
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.FloatLiteral:
		return &object.Float{Value: node.Value}
	case *ast.StringLiteral:
		return &object.String{Value: node.Value}
	case *ast.BooleanLiteral:
		return nativeBoolToBooleanObject(node.Value)
	case *ast.NullLiteral:
		return object.NULL
	case *ast.PrefixExpression:
		right := Eval(node.Right, env, out)
		if isError(right) {
			return right
		}
		return evalPrefixExpression(node.Operator, right)
	case *ast.InfixExpression:
		return evalInfixNode(node, env, out)
	case *ast.BlockStatement:
		return evalBlockStatement(node, env, out)
	case *ast.VarStatement:
		val := Eval(node.Value, env, out)
		if isError(val) {
			return val
		}
		if node.RebindOuter {
			env.Set(node.Name.Value, val)
		} else {
			env.Define(node.Name.Value, val)
		}
		return val
	case *ast.AssignStatement:
		if _, ok := env.Get(node.Name.Value); !ok {
			return newError("no se puede asignar a %q: identificador no definido", node.Name.Value)
		}
		val := Eval(node.Value, env, out)
		if isError(val) {
			return val
		}
		env.Set(node.Name.Value, val)
		return val
	case *ast.ReturnStatement:
		val := Eval(node.ReturnValue, env, out)
		if isError(val) {
			return val
		}
		return &object.ReturnValue{Value: val}
	case *ast.Identifier:
		return evalIdentifier(node, env)
	case *ast.IfExpression:
		return evalIfExpression(node, env, out)
	case *ast.WhileStatement:
		return evalWhileStatement(node, env, out)
	case *ast.ForStatement:
		return evalForStatement(node, env, out)
	case *ast.BreakStatement:
		return object.BREAK
	case *ast.ContinueStatement:
		return object.CONTINUE
	case *ast.PrintStatement:
		val := Eval(node.Value, env, out)
		if isError(val) {
			return val
		}
		fmt.Fprintln(out, val.Inspect())
		return object.NULL
	case *ast.FunctionLiteral:
		params := node.Parameters
		body := node.Body
		return &object.Function{Parameters: params, Env: env, Body: body}
	case *ast.CallExpression:
		function := Eval(node.Function, env, out)
		if isError(function) {
			return function
		}
		args := evalExpressions(node.Arguments, env, out)
		if len(args) == 1 && isError(args[0]) {
			return args[0]
		}
		return applyFunction(function, args, out)
	}
	return object.NULL
}

func evalProgram(program *ast.Program, env *object.Environment, out io.Writer) object.Object {
	var result object.Object = object.NULL
	for _, statement := range program.Statements {
		result = Eval(statement, env, out)
		switch result := result.(type) {
		case *object.ReturnValue:
			return result.Value
		case *object.Error:
			return result
		case *object.BreakSignal:
			return newError("'break' solo puede usarse dentro de un bucle")
		case *object.ContinueSignal:
			return newError("'continue' solo puede usarse dentro de un bucle")
		}
	}
	return result
}

func evalBlockStatement(block *ast.BlockStatement, env *object.Environment, out io.Writer) object.Object {
	var result object.Object = object.NULL
	for _, statement := range block.Statements {
		result = Eval(statement, env, out)
		if result != nil {
			t := result.Type()
			if t == object.RETURN_VALUE_OBJ || t == object.ERROR_OBJ || t == object.BREAK_OBJ || t == object.CONTINUE_OBJ {
				return result
			}
		}
	}
	return result
}

func evalPrefixExpression(operator string, right object.Object) object.Object {
	switch operator {
	case "!":
		return evalBangOperatorExpression(right)
	case "-":
		return evalMinusPrefixOperatorExpression(right)
	default:
		return newError("operador prefijo desconocido: %s%s", operator, right.Type())
	}
}

func evalBangOperatorExpression(right object.Object) object.Object {
	switch right {
	case object.TRUE:
		return object.FALSE
	case object.FALSE:
		return object.TRUE
	case object.NULL:
		return object.TRUE
	default:
		return object.FALSE
	}
}

func evalMinusPrefixOperatorExpression(right object.Object) object.Object {
	switch value := right.(type) {
	case *object.Integer:
		return &object.Integer{Value: -value.Value}
	case *object.Float:
		return &object.Float{Value: -value.Value}
	default:
		return newError("operador '-' no soportado para %s", right.Type())
	}
}

func evalInfixNode(node *ast.InfixExpression, env *object.Environment, out io.Writer) object.Object {
	// Short-circuit logical operators.
	if node.Operator == "&&" || node.Operator == "and" {
		left := Eval(node.Left, env, out)
		if isError(left) {
			return left
		}
		if !isTruthy(left) {
			return object.FALSE
		}
		right := Eval(node.Right, env, out)
		if isError(right) {
			return right
		}
		return nativeBoolToBooleanObject(isTruthy(right))
	}
	if node.Operator == "||" || node.Operator == "or" {
		left := Eval(node.Left, env, out)
		if isError(left) {
			return left
		}
		if isTruthy(left) {
			return object.TRUE
		}
		right := Eval(node.Right, env, out)
		if isError(right) {
			return right
		}
		return nativeBoolToBooleanObject(isTruthy(right))
	}

	left := Eval(node.Left, env, out)
	if isError(left) {
		return left
	}
	right := Eval(node.Right, env, out)
	if isError(right) {
		return right
	}
	return evalInfixExpression(node.Operator, left, right)
}

func evalInfixExpression(operator string, left, right object.Object) object.Object {
	if isNumeric(left) && isNumeric(right) {
		return evalNumericInfixExpression(operator, left, right)
	}

	switch {
	case left.Type() == object.STRING_OBJ && right.Type() == object.STRING_OBJ:
		return evalStringInfixExpression(operator, left.(*object.String), right.(*object.String))
	case operator == "==":
		return nativeBoolToBooleanObject(objectsEqual(left, right))
	case operator == "!=":
		return nativeBoolToBooleanObject(!objectsEqual(left, right))
	default:
		return newError("operación no soportada: %s %s %s", left.Type(), operator, right.Type())
	}
}

func evalNumericInfixExpression(operator string, left, right object.Object) object.Object {
	// Preserve integer results when both inputs are integers and the operation allows it.
	li, leftIsInt := left.(*object.Integer)
	ri, rightIsInt := right.(*object.Integer)
	if leftIsInt && rightIsInt {
		switch operator {
		case "+":
			return &object.Integer{Value: li.Value + ri.Value}
		case "-":
			return &object.Integer{Value: li.Value - ri.Value}
		case "*":
			return &object.Integer{Value: li.Value * ri.Value}
		case "/":
			if ri.Value == 0 {
				return newError("división por cero")
			}
			return &object.Float{Value: float64(li.Value) / float64(ri.Value)}
		case "%":
			if ri.Value == 0 {
				return newError("módulo por cero")
			}
			return &object.Integer{Value: li.Value % ri.Value}
		case "^":
			if ri.Value >= 0 {
				return &object.Integer{Value: int64(math.Pow(float64(li.Value), float64(ri.Value)))}
			}
			return &object.Float{Value: math.Pow(float64(li.Value), float64(ri.Value))}
		case "<":
			return nativeBoolToBooleanObject(li.Value < ri.Value)
		case "<=":
			return nativeBoolToBooleanObject(li.Value <= ri.Value)
		case ">":
			return nativeBoolToBooleanObject(li.Value > ri.Value)
		case ">=":
			return nativeBoolToBooleanObject(li.Value >= ri.Value)
		case "==":
			return nativeBoolToBooleanObject(li.Value == ri.Value)
		case "!=":
			return nativeBoolToBooleanObject(li.Value != ri.Value)
		}
	}

	lf := numericValue(left)
	rf := numericValue(right)
	switch operator {
	case "+":
		return &object.Float{Value: lf + rf}
	case "-":
		return &object.Float{Value: lf - rf}
	case "*":
		return &object.Float{Value: lf * rf}
	case "/":
		if rf == 0 {
			return newError("división por cero")
		}
		return &object.Float{Value: lf / rf}
	case "%":
		if rf == 0 {
			return newError("módulo por cero")
		}
		return &object.Float{Value: math.Mod(lf, rf)}
	case "^":
		return &object.Float{Value: math.Pow(lf, rf)}
	case "<":
		return nativeBoolToBooleanObject(lf < rf)
	case "<=":
		return nativeBoolToBooleanObject(lf <= rf)
	case ">":
		return nativeBoolToBooleanObject(lf > rf)
	case ">=":
		return nativeBoolToBooleanObject(lf >= rf)
	case "==":
		return nativeBoolToBooleanObject(lf == rf)
	case "!=":
		return nativeBoolToBooleanObject(lf != rf)
	}
	return newError("operador numérico desconocido: %s", operator)
}

func evalStringInfixExpression(operator string, left, right *object.String) object.Object {
	switch operator {
	case "+":
		return &object.String{Value: left.Value + right.Value}
	case "==":
		return nativeBoolToBooleanObject(left.Value == right.Value)
	case "!=":
		return nativeBoolToBooleanObject(left.Value != right.Value)
	default:
		return newError("operador %q no soportado para STRING", operator)
	}
}

func evalIfExpression(ie *ast.IfExpression, env *object.Environment, out io.Writer) object.Object {
	for _, branch := range ie.Branches {
		condition := Eval(branch.Condition, env, out)
		if isError(condition) {
			return condition
		}
		if isTruthy(condition) {
			blockEnv := object.NewEnclosedEnvironment(env)
			return Eval(branch.Body, blockEnv, out)
		}
	}
	if ie.Alternative != nil {
		blockEnv := object.NewEnclosedEnvironment(env)
		return Eval(ie.Alternative, blockEnv, out)
	}
	return object.NULL
}

func evalWhileStatement(ws *ast.WhileStatement, env *object.Environment, out io.Writer) object.Object {
	var result object.Object = object.NULL
	for {
		condition := Eval(ws.Condition, env, out)
		if isError(condition) {
			return condition
		}
		if !isTruthy(condition) {
			break
		}
		bodyEnv := object.NewEnclosedEnvironment(env)
		result = Eval(ws.Body, bodyEnv, out)
		switch result.Type() {
		case object.BREAK_OBJ:
			return object.NULL
		case object.CONTINUE_OBJ:
			continue
		case object.RETURN_VALUE_OBJ, object.ERROR_OBJ:
			return result
		}
	}
	return result
}

func evalForStatement(fs *ast.ForStatement, env *object.Environment, out io.Writer) object.Object {
	var result object.Object = object.NULL
	if fs.Init != nil {
		result = Eval(fs.Init, env, out)
		if isError(result) {
			return result
		}
	}
	for {
		if fs.Condition != nil {
			condition := Eval(fs.Condition, env, out)
			if isError(condition) {
				return condition
			}
			if !isTruthy(condition) {
				break
			}
		}

		bodyEnv := object.NewEnclosedEnvironment(env)
		result = Eval(fs.Body, bodyEnv, out)
		switch result.Type() {
		case object.BREAK_OBJ:
			return object.NULL
		case object.RETURN_VALUE_OBJ, object.ERROR_OBJ:
			return result
		}

		if fs.Update != nil {
			updateResult := Eval(fs.Update, env, out)
			if isError(updateResult) {
				return updateResult
			}
		}

		if result.Type() == object.CONTINUE_OBJ {
			continue
		}
	}
	return result
}

func evalIdentifier(node *ast.Identifier, env *object.Environment) object.Object {
	if val, ok := env.Get(node.Value); ok {
		return val
	}
	return newError("identificador no encontrado: %s", node.Value)
}

func evalExpressions(exps []ast.Expression, env *object.Environment, out io.Writer) []object.Object {
	var result []object.Object
	for _, e := range exps {
		evaluated := Eval(e, env, out)
		if isError(evaluated) {
			return []object.Object{evaluated}
		}
		result = append(result, evaluated)
	}
	return result
}

func applyFunction(fn object.Object, args []object.Object, out io.Writer) object.Object {
	function, ok := fn.(*object.Function)
	if !ok {
		return newError("intento de llamar un valor no-función: %s", fn.Type())
	}
	if len(args) != len(function.Parameters) {
		return newError("cantidad de argumentos inválida: se esperaban %d, llegaron %d", len(function.Parameters), len(args))
	}
	extendedEnv := object.NewEnclosedEnvironment(function.Env)
	for paramIdx, param := range function.Parameters {
		extendedEnv.Define(param.Value, args[paramIdx])
	}
	evaluated := Eval(function.Body, extendedEnv, out)
	if returnValue, ok := evaluated.(*object.ReturnValue); ok {
		return returnValue.Value
	}
	return evaluated
}

func nativeBoolToBooleanObject(input bool) *object.Boolean {
	if input {
		return object.TRUE
	}
	return object.FALSE
}

func isTruthy(obj object.Object) bool {
	switch obj {
	case object.NULL:
		return false
	case object.TRUE:
		return true
	case object.FALSE:
		return false
	default:
		return true
	}
}

func isError(obj object.Object) bool {
	return obj != nil && obj.Type() == object.ERROR_OBJ
}

func newError(format string, a ...interface{}) *object.Error {
	return &object.Error{Message: fmt.Sprintf(format, a...)}
}

func isNumeric(obj object.Object) bool {
	return obj.Type() == object.INTEGER_OBJ || obj.Type() == object.FLOAT_OBJ
}

func numericValue(obj object.Object) float64 {
	switch v := obj.(type) {
	case *object.Integer:
		return float64(v.Value)
	case *object.Float:
		return v.Value
	default:
		return 0
	}
}

func objectsEqual(left, right object.Object) bool {
	if left.Type() != right.Type() {
		return false
	}
	switch l := left.(type) {
	case *object.Integer:
		return l.Value == right.(*object.Integer).Value
	case *object.Float:
		return l.Value == right.(*object.Float).Value
	case *object.String:
		return l.Value == right.(*object.String).Value
	case *object.Boolean:
		return l.Value == right.(*object.Boolean).Value
	case *object.Null:
		return true
	default:
		return left == right
	}
}
