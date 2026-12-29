package probe

import "testing"

func TestHideObfuscatedClasses(t *testing.T) {
	for in, want := range map[string]string{
		"value of type `com.ubnt.k.e.f.UPcQwcvxgqWoXuA` from":  "value of type `com.ubnt.*` from",
		"No enum constant com.ubnt.k.e.s.ctLYrciI.NOT_A_VALUE": "No enum constant com.ubnt.*.NOT_A_VALUE",
		"api.err.InvalidPayload":                               "api.err.InvalidPayload",
	} {
		if got := HideObfuscatedClasses(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestSpringValidationFields(t *testing.T) {
	fieldErr := func(f string) string {
		return "[Field error in object 'TLBZlIPPxYdAQ' on field '" + f + "': rejected value [null]; " +
			"codes [NotNull.TLBZlIPPxYdAQ." + f + ",NotNull]; arguments " +
			"[org.springframework.context.support.DefaultMessageSourceResolvable: codes [x." + f + "]; " +
			"arguments []; default message [" + f + "]]; default message [must not be null]]"
	}
	head := "Validation failed for argument [1] in public com.ubnt.i.b.P.TLBZlIPPxYdAQ " +
		"com.ubnt.net.l.T.pLZcbZDS.TbFu(com.ubnt.data.uvRefXB,com.ubnt.i.b.P.TLBZlIPPxYdAQ) with 2 errors: "
	want := "interfaces[0].cost (must not be null), interfaces[0].priority (must not be null)"
	for _, order := range [][2]string{{"interfaces[0].cost", "interfaces[0].priority"}, {"interfaces[0].priority", "interfaces[0].cost"}} {
		got, ok := SpringValidationFields(head + fieldErr(order[0]) + " " + fieldErr(order[1]) + " ")
		if !ok || got != want {
			t.Errorf("%v first: got %q, %v; want %q", order[0], got, ok, want)
		}
	}
	if _, ok := SpringValidationFields(head + fieldErr("interfaces[0].cost")); ok {
		t.Error("a message with fewer field errors than it states must be kept as it is")
	}
	if _, ok := SpringValidationFields("api.err.InvalidPayload"); ok {
		t.Error("a message of another kind must be kept as it is")
	}
}
