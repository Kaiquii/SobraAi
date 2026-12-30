package reports

import "testing"

func TestWidgetMoneyMatchesMobileFormatting(t *testing.T) {
	for _, tc := range []struct {
		value float64
		want  string
	}{{0, "R$ 0,00"}, {1000, "R$ 1.000,00"}, {-987654.32, "-R$ 987.654,32"}, {1.235, "R$ 1,24"}} {
		if actual := widgetMoney(tc.value); actual != tc.want {
			t.Errorf("%v: %q != %q", tc.value, actual, tc.want)
		}
	}
}
