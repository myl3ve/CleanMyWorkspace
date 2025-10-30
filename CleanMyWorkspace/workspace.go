package cleanmyworkspace

func GenererateWorkSpace() *[][]*string {
    dechets := []string{
        "Emballage de fast-food",
        "Canette de soda",
        "Paquet de confiserie",
        "Goblet",
        "Mouchoir en papier",
        "Papier de brouillon",
        "Reste de nuggets",
        "Emballage de sandwich",
    }

    lignes := 6
    colonnes := 10
    workspace := make([][]*string, lignes)

    for i := 0; i < lignes; i++ {
        workspace[i] = make([]*string, colonnes)
        for j := 0; j < colonnes; j++ {
            if (i+j)%3 == 0 {
                val := dechets[(i+j)%len(dechets)]
                workspace[i][j] = &[]string{val}[0]
            } else {
                workspace[i][j] = nil
            }
        }
    }

    return &workspace
}
