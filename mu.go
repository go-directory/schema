package schema

type MatchingRuleUseProperties struct {
	APPLIES map[uint]map[uint]struct{}
	APPORD  map[uint][]uint
	STRING  map[uint]string

	Total   *counter
	Visible *counter
	Hidden  *counter
	schema  *SubschemaSubentry
}

func (r MatchingRuleUseProperties) Resolve(term []byte) (
	noid, princ []byte,
	descrs [][]byte,
	n uint,
) {
	coid, cprinc, cdescrs, c := r.schema.mr.Resolve(term)
	if coid != nil {
		if _, found := r.APPORD[c]; found {
			emitT("%T.Resolve: id=%q princ=%q id=%d",
				r, coid, cprinc, c)
			noid = coid
			princ = cprinc
			descrs = cdescrs
			n = c
		}
	}

	return
}

func (r MatchingRuleUseProperties) Advertise(id []byte) bool {
	coid, _, _, _ := r.Resolve(id)
	adv := r.schema.mr.Advertise(coid)
	emitT("%T.Advertise: id=%q (%s) advertised=%t",
		r, coid, id, adv)
	return adv
}

func (r MatchingRuleUseProperties) Get(id []byte) string {
	var s string
	if noid, _, _, n := r.schema.mr.Resolve(id); noid != nil {
		if _, found := r.STRING[n]; found {
			s = r.STRING[n]
		}
	}

	return s
}

func (r MatchingRuleUseProperties) String() string {
	bld := strBuilder{}
	for i := 0; i < len(r.schema.mr.ORD); i++ {
		x := r.schema.mr.ORD[i]
		_, present := r.STRING[x]
		if id := r.schema.mr.ID[x]; present && r.schema.mr.Advertise(id) {
			bld.WriteString(headerTokens[6])
			bld.WriteRune(' ')
			bld.WriteString(r.STRING[x])
			bld.WriteRune(10)
		}
	}

	return bld.String()
}

func initMatchingRuleUseProperties(sch *SubschemaSubentry) (mup *MatchingRuleUseProperties) {
	mup = &MatchingRuleUseProperties{
		APPLIES: make(map[uint]map[uint]struct{}),
		APPORD:  make(map[uint][]uint),
		STRING:  make(map[uint]string),
		schema:  sch,
	}

	return
}

func (r *MatchingRuleUseProperties) commit(def attributeTypeDefinition) {
	for _, mr := range [][]byte{
		def.equality,
		def.substring,
		def.ordering,
	} {
		if len(mr) > 0 {
			if moid, _, _, n := r.schema.mr.Resolve(mr); moid != nil {
				if _, found := r.APPLIES[n]; !found {
					r.APPLIES[n] = make(map[uint]struct{})
				}
				r.APPLIES[n][def.n] = struct{}{}

				if _, found := r.APPORD[n]; !found {
					r.APPORD[n] = make([]uint, 0)
					if r.Advertise(moid) {
						r.Visible.Increment()
						r.schema.Visible.Increment()
					} else {
						r.Hidden.Increment()
						r.schema.Hidden.Increment()
					}
				}
				r.APPORD[n] = append(r.APPORD[n], def.n)

				r.makeString(n)
				emitT("%T.commit[id:%d] at=%q mr=%q",
					*r, n, def.noid, moid)
			}
		}
	}

}

/*
makeString returns an error following an attempt to create the string
representation of the specified definition.

If successful, the string value is written to the underlying receiver
STRING map.

If the input id (numeric OID) is not registered, an error is returned.
*/
func (r *MatchingRuleUseProperties) makeString(id uint) (err error) {
	applies, _ := r.APPORD[id]
	if len(applies) == 0 {
		return
	}

	noid := r.schema.mr.ID[id]
	descrs := r.schema.mr.DESCR[id]

	bld := &strBuilder{}
	bld.WriteRune('(')
	bld.WriteRune(' ')
	bld.Write(noid)
	bld.Write(definitionName(descrs))

	if text, found := r.schema.mr.TEXT[id]; found {
		bld.Write(definitionDescription(text))
	}

	if _, found := r.schema.mr.OBS[id]; found {
		bld.WriteString(` OBSOLETE`)
	}

	var appl [][]byte
	for i := 0; i < len(applies); i++ {
		princ := r.schema.at.PRINC[applies[i]]
		appl = append(appl, princ)
	}
	bld.Write(definitionMVDescriptors(`APPLIES`, appl))

	if ext, found := r.schema.mr.EXT[id]; found {
		bld.Write(stringExtensions(ext))
	}

	bld.WriteRune(' ')
	bld.WriteRune(')')
	r.STRING[id] = bld.String()
	return
}
