package example

import "testing"

func openSecond() (int, *Resource) {
	return 0, open()
}

func arrangedSecond(t *testing.T) (int, *Resource) {
	return 0, arranged(t)
}

func openThird() (int, error, *Resource) {
	return 0, nil, open()
}

func SecondOfTwoBuilt() {
	o := &Option{}
	o.Resource = func() *Resource {
		_, second := openSecond()

		return second
	}
	consume(o)
}

func SecondOfTwoArranged(t *testing.T) {
	o := &Option{}
	o.Resource = func() *Resource {
		_, arrangedValue := arrangedSecond(t)

		return arrangedValue
	}
	consume(o)
}

func ThirdOfThreeBuilt() {
	o := &Option{}
	o.Resource = func() *Resource {
		_, _, third := openThird()

		return third
	}
	consume(o)
}

func arrangedFirst(t *testing.T) (*Resource, error) {
	return arranged(t), nil
}

func FirstOfTwoArranged(t *testing.T) {
	o := &Option{}
	o.Resource = func() *Resource {
		first, _ := arrangedFirst(t)

		return first
	}
	consume(o)
}

func openChecked() (*Resource, error) {
	result := open()

	if result.done == nil {
		result.Close()

		return nil, errNotOpened
	}

	return result, nil
}

func CheckedConstructor() {
	o := &Option{}
	o.Resource = func() *Resource {
		checked, e := openChecked()

		if e != nil {
			panic(e)
		}

		return checked
	}
	consume(o)
}
